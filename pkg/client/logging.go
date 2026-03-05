package client

import (
	"context"
	"log/slog"
	"time"

	"github.com/dsx137/e2ee_demo/internal/common"
	"github.com/dsx137/e2ee_demo/pkg/client/subscriber"
)

type MiddlewareLogging struct {
	Client
}

func WithLogging(c Client) (Client, error) {
	if middleware, ok := c.(*MiddlewareLogging); ok {
		return middleware, nil
	}

	m := &MiddlewareLogging{Client: c}
	if provider, ok := c.(subscriberProvider); ok {
		m.bindSubscriber(provider.subscriberComponent())
	}

	return m, nil
}

func (c *MiddlewareLogging) subscriberComponent() *subscriber.Component {
	provider, ok := c.Client.(subscriberProvider)
	if !ok {
		return nil
	}
	return provider.subscriberComponent()
}

func (c *MiddlewareLogging) setSubscriber(component *subscriber.Component, cancel context.CancelFunc, unsubscribe func()) {
	owner, ok := c.Client.(subscriberOwner)
	if !ok {
		return
	}
	owner.setSubscriber(component, cancel, unsubscribe)
}

func (c *MiddlewareLogging) Close() {
	start := time.Now()
	user := c.User()
	c.Client.Close()
	slog.Info("client close done",
		"method", "Close",
		"user_id", user.UserId.Id,
		"device_id", user.UserId.DeviceId,
		"cost", time.Since(start),
	)
}

func (c *MiddlewareLogging) CreateConversation(convId string) error {
	start := time.Now()
	user := c.User()
	err := c.Client.CreateConversation(convId)
	if err != nil {
		slog.Error("client create conversation failed",
			"method", "CreateConversation",
			"conversation_id", convId,
			"user_id", user.UserId.Id,
			"device_id", user.UserId.DeviceId,
			"error", err,
		)
		return err
	}

	slog.Info("client create conversation done",
		"method", "CreateConversation",
		"conversation_id", convId,
		"user_id", user.UserId.Id,
		"device_id", user.UserId.DeviceId,
		"cost", time.Since(start),
	)
	return nil
}

func (c *MiddlewareLogging) JoinConversation(convId string) error {
	start := time.Now()
	user := c.User()
	err := c.Client.JoinConversation(convId)
	if err != nil {
		slog.Error("client join conversation failed",
			"method", "JoinConversation",
			"conversation_id", convId,
			"user_id", user.UserId.Id,
			"device_id", user.UserId.DeviceId,
			"error", err,
		)
		return err
	}

	slog.Info("client join conversation done",
		"method", "JoinConversation",
		"conversation_id", convId,
		"user_id", user.UserId.Id,
		"device_id", user.UserId.DeviceId,
		"cost", time.Since(start),
	)
	return nil
}

func (c *MiddlewareLogging) LeaveConversation(convId string) error {
	start := time.Now()
	user := c.User()
	err := c.Client.LeaveConversation(convId)
	if err != nil {
		slog.Error("client leave conversation failed",
			"method", "LeaveConversation",
			"conversation_id", convId,
			"user_id", user.UserId.Id,
			"device_id", user.UserId.DeviceId,
			"error", err,
		)
		return err
	}

	slog.Info("client leave conversation done",
		"method", "LeaveConversation",
		"conversation_id", convId,
		"user_id", user.UserId.Id,
		"device_id", user.UserId.DeviceId,
		"cost", time.Since(start),
	)
	return nil
}

func (c *MiddlewareLogging) SendMessage(convId string, msgType common.MessageType, payload string) error {
	start := time.Now()
	user := c.User()
	err := c.Client.SendMessage(convId, msgType, payload)
	if err != nil {
		slog.Error("client send message failed",
			"method", "SendMessage",
			"conversation_id", convId,
			"user_id", user.UserId.Id,
			"device_id", user.UserId.DeviceId,
			"msg_type", msgType,
			"payload_len", len(payload),
			"error", err,
		)
		return err
	}

	slog.Info("client send message done",
		"method", "SendMessage",
		"conversation_id", convId,
		"user_id", user.UserId.Id,
		"device_id", user.UserId.DeviceId,
		"msg_type", msgType,
		"payload_len", len(payload),
		"cost", time.Since(start),
	)
	return nil
}

func (c *MiddlewareLogging) SendTextMessage(convId string, payload string) error {
	start := time.Now()
	user := c.User()
	err := c.Client.SendTextMessage(convId, payload)
	if err != nil {
		slog.Error("client send text message failed",
			"method", "SendTextMessage",
			"conversation_id", convId,
			"user_id", user.UserId.Id,
			"device_id", user.UserId.DeviceId,
			"payload_len", len(payload),
			"error", err,
		)
		return err
	}

	slog.Info("client send text message done",
		"method", "SendTextMessage",
		"conversation_id", convId,
		"user_id", user.UserId.Id,
		"device_id", user.UserId.DeviceId,
		"payload_len", len(payload),
		"cost", time.Since(start),
	)
	return nil
}

func (c *MiddlewareLogging) GetMessages(convId string, seq int) ([]common.Message, error) {
	start := time.Now()
	user := c.User()
	messages, err := c.Client.GetMessages(convId, seq)
	if err != nil {
		slog.Error("client get messages failed",
			"method", "GetMessages",
			"conversation_id", convId,
			"user_id", user.UserId.Id,
			"device_id", user.UserId.DeviceId,
			"seq", seq,
			"error", err,
		)
		return messages, err
	}

	slog.Info("client get messages done",
		"method", "GetMessages",
		"conversation_id", convId,
		"user_id", user.UserId.Id,
		"device_id", user.UserId.DeviceId,
		"seq", seq,
		"message_count", len(messages),
		"cost", time.Since(start),
	)
	return messages, nil
}

func (c *MiddlewareLogging) bindSubscriber(component *subscriber.Component) {
	if component == nil {
		return
	}

	component.SetErrorHandler(func(envelop common.NotificationEnvelop, err error) {
		user := c.User()
		slog.Error("client notification handling failed",
			"method", "onNotificationError",
			"user_id", user.UserId.Id,
			"device_id", user.UserId.DeviceId,
			"type", envelop.Type,
			"error", err,
		)
	})

	component.Bind(common.NotificationTypeMsg, func(payload string) error {
		user := c.User()
		slog.Info("msg notification received",
			"method", "onNotification",
			"user_id", user.UserId.Id,
			"device_id", user.UserId.DeviceId,
			"type", common.NotificationTypeMsg,
			"payload", payload,
		)
		return nil
	})

	component.Bind(common.NotificationTypeDevice, func(payload string) error {
		user := c.User()
		slog.Info("device notification received",
			"method", "onNotification",
			"user_id", user.UserId.Id,
			"device_id", user.UserId.DeviceId,
			"type", common.NotificationTypeDevice,
			"payload", payload,
		)
		return nil
	})
}
