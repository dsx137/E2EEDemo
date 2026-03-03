package client

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/dsx137/e2ee_demo/pkg/notification"
	"github.com/dsx137/gg-kit/pkg/ggkit"
	"github.com/sirupsen/logrus"
)

type MiddlewareSubscriber struct {
	Client

	cancel      context.CancelFunc
	unsubscribe func()
	closeOnce   sync.Once

	msgCh    chan notification.Msg
	deviceCh chan notification.Device
}

func WithSubscriber(c Client) (Client, error) {
	if middleware, ok := c.(*MiddlewareSubscriber); ok {
		return middleware, nil
	}

	base, ok := c.(*Impl)
	if !ok {
		return nil, ErrUnsupportedSubscriberBase
	}

	notifyCh, err := base.server.Subscribe(base.user.UserId)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	m := &MiddlewareSubscriber{
		Client:      c,
		cancel:      cancel,
		unsubscribe: func() { base.server.Unsubscribe(base.user.UserId) },
		msgCh:       make(chan notification.Msg, 100),
		deviceCh:    make(chan notification.Device, 100),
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

func (c *MiddlewareSubscriber) onMsgNotification(payload notification.Msg) {
	user := c.User()
	logrus.WithFields(logrus.Fields{
		"method":          "onMsgNotification",
		"user_id":         user.UserId.Id,
		"device_id":       user.UserId.DeviceId,
		"conversation_id": payload.ConversationId,
	}).Debug("msg notification received")
}

func (c *MiddlewareSubscriber) onDeviceNotification(payload notification.Device) {
	user := c.User()
	logrus.WithFields(logrus.Fields{
		"method":    "onDeviceNotification",
		"user_id":   user.UserId.Id,
		"device_id": user.UserId.DeviceId,
		"payload":   payload,
	}).Debug("device notification received")
}

func (c *MiddlewareSubscriber) listenNotifications(ctx context.Context, notifyCh <-chan notification.Envelop) {
	defer close(c.msgCh)
	defer close(c.deviceCh)

	for {
		select {
		case <-ctx.Done():
			return
		case envelop, ok := <-notifyCh:
			if !ok {
				if ctx.Err() == nil {
					user := c.User()
					logrus.WithError(ErrNotificationChannelClosed).WithFields(logrus.Fields{
						"method":    "listenNotifications",
						"user_id":   user.UserId.Id,
						"device_id": user.UserId.DeviceId,
					}).Error("notification channel closed")
				}
				return
			}

			c.handleNotification(envelop)
		}
	}
}

func (c *MiddlewareSubscriber) handleNotification(envelop notification.Envelop) {
	user := c.User()

	switch envelop.Type {
	case notification.NotificationTypeMsg:
		if err := pushNotification(envelop.Payload, c.msgCh, ErrMsgNotificationDropped); err != nil {
			logrus.WithError(err).WithFields(logrus.Fields{
				"method":    "handleMsgNotification",
				"user_id":   user.UserId.Id,
				"device_id": user.UserId.DeviceId,
			}).Error("failed to handle msg notification")
		}
	case notification.NotificationTypeDevice:
		if err := pushNotification(envelop.Payload, c.deviceCh, ErrDeviceNotificationDropped); err != nil {
			logrus.WithError(err).WithFields(logrus.Fields{
				"method":    "handleDeviceNotification",
				"user_id":   user.UserId.Id,
				"device_id": user.UserId.DeviceId,
			}).Error("failed to handle device notification")
		}
	default:
		logrus.WithError(ErrUnexpectedNotification).WithFields(logrus.Fields{
			"method":    "handleNotification",
			"user_id":   user.UserId.Id,
			"device_id": user.UserId.DeviceId,
			"type":      envelop.Type,
		}).Error("unknown notification type")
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
	ggkit.ConsumeWithCtx(ctx, ch, func(_p0 T) bool {
		fn(_p0)
		return true
	})
}
