package client

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"github.com/dsx137/e2ee_demo/internal/common"
	"github.com/dsx137/gg-kit/pkg/ggkit"
)

type MiddlewareSubscriber struct {
	Client

	cancel      context.CancelFunc
	unsubscribe func()
	closeOnce   sync.Once

	msgCh    chan common.NotificationMsg
	deviceCh chan common.NotificationDevice
}

func WithSubscriber(c Client) (Client, error) {
	userId := c.User().UserId

	notifyCh, err := c.Server().Subscribe(userId)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	m := &MiddlewareSubscriber{
		Client:      c,
		cancel:      cancel,
		unsubscribe: func() { c.Server().Unsubscribe(userId) },
		msgCh:       make(chan common.NotificationMsg, 100),
		deviceCh:    make(chan common.NotificationDevice, 100),
	}

	m.initNotificationConsumers(ctx)
	go m.listenNotifications(ctx, notifyCh)
	return m, nil
}

func (c *MiddlewareSubscriber) Close() {
	c.closeOnce.Do(func() {
		c.cancel()
		c.unsubscribe()
		c.Client.Close()
	})
}

func (c *MiddlewareSubscriber) initNotificationConsumers(ctx context.Context) {
	go consume(ctx, c.msgCh, c.onMsgNotification)
	go consume(ctx, c.deviceCh, c.onDeviceNotification)
}

func (c *MiddlewareSubscriber) onMsgNotification(payload common.NotificationMsg) {
	user := c.User()
	slog.Info("msg notification received",
		"method", "onMsgNotification",
		"user_id", user.UserId.Id,
		"device_id", user.UserId.DeviceId,
		"conversation_id", payload.ConversationId,
	)
}

func (c *MiddlewareSubscriber) onDeviceNotification(payload common.NotificationDevice) {
	user := c.User()
	slog.Info("device notification received",
		"method", "onDeviceNotification",
		"user_id", user.UserId.Id,
		"device_id", user.UserId.DeviceId,
		"payload", payload,
	)
}

func (c *MiddlewareSubscriber) listenNotifications(ctx context.Context, notifyCh <-chan common.NotificationEnvelop) {
	defer close(c.msgCh)
	defer close(c.deviceCh)

	consume(ctx, notifyCh, c.handleNotification)
	if ctx.Err() == nil {
		user := c.User()
		slog.Error("notification channel closed",
			"method", "listenNotifications",
			"user_id", user.UserId.Id,
			"device_id", user.UserId.DeviceId,
			"error", ErrNotificationChannelClosed,
		)
	}
}

func (c *MiddlewareSubscriber) handleNotification(envelop common.NotificationEnvelop) {
	user := c.User()

	switch envelop.Type {
	case common.NotificationTypeMsg:
		if err := pushNotification(envelop.Payload, c.msgCh, ErrMsgNotificationDropped); err != nil {
			slog.Error("failed to handle msg notification",
				"method", "handleMsgNotification",
				"user_id", user.UserId.Id,
				"device_id", user.UserId.DeviceId,
				"error", err,
			)
		}
	case common.NotificationTypeDevice:
		if err := pushNotification(envelop.Payload, c.deviceCh, ErrDeviceNotificationDropped); err != nil {
			slog.Error("failed to handle device notification",
				"method", "handleDeviceNotification",
				"user_id", user.UserId.Id,
				"device_id", user.UserId.DeviceId,
				"error", err,
			)
		}
	default:
		slog.Error("unknown notification type",
			"method", "handleNotification",
			"user_id", user.UserId.Id,
			"device_id", user.UserId.DeviceId,
			"type", envelop.Type,
			"error", ErrUnexpectedNotification,
		)
	}
}

func pushNotification[T any](payload string, ch chan<- T, droppedErr error) error {
	notif, err := ggkit.BindR(func(x *T) error {
		return json.Unmarshal([]byte(payload), x)
	})
	if err != nil {
		return err
	}

	select {
	case ch <- *notif:
		return nil
	default:
		return droppedErr
	}
}

func consume[T any](ctx context.Context, ch <-chan T, fn func(T)) {
	ggkit.ConsumeWithCtx(ctx, ch, func(v T) bool {
		fn(v)
		return true
	})
}
