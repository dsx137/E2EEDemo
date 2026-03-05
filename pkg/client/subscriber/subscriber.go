package subscriber

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/dsx137/e2ee_demo/internal/common"
	"github.com/dsx137/gg-kit/pkg/ggkit"
)

var (
	ErrNotificationChannelClosed = errors.New("notification channel closed")
	ErrNotificationHandlerAbsent = errors.New("notification handler absent")
)

type NotificationErrorHandler func(envelop common.NotificationEnvelop, err error)
type NotificationHandler func(payload string) error

type Component struct {
	notifyCh <-chan common.NotificationEnvelop
	handlers *ggkit.SyncMap[common.NotificationType, NotificationHandler]
	onError  NotificationErrorHandler
}

func New(notifyCh <-chan common.NotificationEnvelop) *Component {
	return &Component{
		notifyCh: notifyCh,
		handlers: ggkit.NewSyncMap[common.NotificationType, NotificationHandler](),
		onError:  func(_ common.NotificationEnvelop, _ error) {},
	}
}

func (c *Component) SetErrorHandler(handler NotificationErrorHandler) {
	if handler == nil {
		c.onError = func(_ common.NotificationEnvelop, _ error) {}
		return
	}
	c.onError = handler
}

func (c *Component) Bind(notificationType common.NotificationType, handler NotificationHandler) {
	c.handlers.Store(notificationType, handler)
}

func (c *Component) Unbind(notificationType common.NotificationType) {
	c.handlers.Delete(notificationType)
}

func Bind[T any](c *Component, notificationType common.NotificationType, handler func(payload T)) {
	c.Bind(notificationType, func(rawPayload string) error {
		return pushNotification(rawPayload, handler)
	})
}

func (c *Component) Listen(ctx context.Context) {
	consume(ctx, c.notifyCh, c.handleNotification)
	if ctx.Err() == nil {
		c.onError(common.NotificationEnvelop{}, ErrNotificationChannelClosed)
	}
}

func (c *Component) handleNotification(envelop common.NotificationEnvelop) {
	handler, exists := c.handlers.Load(envelop.Type)
	if !exists {
		c.onError(envelop, fmt.Errorf("%w: %s", ErrNotificationHandlerAbsent, envelop.Type))
		return
	}

	if err := handler(envelop.Payload); err != nil {
		c.onError(envelop, err)
	}
}

func pushNotification[T any](payload string, handler func(payload T)) error {
	notif, err := ggkit.BindR(func(x *T) error {
		return json.Unmarshal([]byte(payload), x)
	})
	if err != nil {
		return err
	}
	handler(*notif)
	return nil
}

func consume[T any](ctx context.Context, ch <-chan T, fn func(T)) {
	ggkit.ConsumeWithCtx(ctx, ch, func(v T) bool {
		fn(v)
		return true
	})
}
