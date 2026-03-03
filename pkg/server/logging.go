package server

import (
	"log/slog"
	"time"

	"github.com/dsx137/e2ee_demo/internal/common"
	"github.com/dsx137/e2ee_demo/internal/notification"
)

type MiddlewareLogging struct {
	Server
}

func WithLogging(server Server) (Server, error) {
	if middleware, ok := server.(*MiddlewareLogging); ok {
		return middleware, nil
	}

	return &MiddlewareLogging{
		Server: server,
	}, nil
}

func (s *MiddlewareLogging) Subscribe(userId common.UserId) (<-chan notification.NotificationEnvelop, error) {
	start := time.Now()
	ch, err := s.Server.Subscribe(userId)
	if err != nil {
		slog.Error("server subscribe failed",
			"method", "Subscribe",
			"user_id", userId.Id,
			"device_id", userId.DeviceId,
			"error", err,
		)
		return ch, err
	}
	slog.Info("server subscribe done",
		"method", "Subscribe",
		"user_id", userId.Id,
		"device_id", userId.DeviceId,
		"cost", time.Since(start),
	)
	return ch, nil
}

func (s *MiddlewareLogging) Unsubscribe(userId common.UserId) {
	start := time.Now()
	s.Server.Unsubscribe(userId)
	slog.Info("server unsubscribe done",
		"method", "Unsubscribe",
		"user_id", userId.Id,
		"device_id", userId.DeviceId,
		"cost", time.Since(start),
	)
}

func (s *MiddlewareLogging) CreateConversation(id string) error {
	start := time.Now()
	err := s.Server.CreateConversation(id)
	if err != nil {
		slog.Error("create conversation failed",
			"method", "CreateConversation",
			"conversation_id", id,
			"error", err,
		)
		return err
	}
	slog.Info("create conversation done",
		"method", "CreateConversation",
		"conversation_id", id,
		"cost", time.Since(start),
	)
	return nil
}

func (s *MiddlewareLogging) DeleteConversation(id string) {
	start := time.Now()
	s.Server.DeleteConversation(id)
	slog.Info("delete conversation done",
		"method", "DeleteConversation",
		"conversation_id", id,
		"cost", time.Since(start),
	)
}

func (s *MiddlewareLogging) JoinConversation(convId string, user common.User) error {
	start := time.Now()
	err := s.Server.JoinConversation(convId, user)
	if err != nil {
		slog.Error("join conversation failed",
			"method", "JoinConversation",
			"conversation_id", convId,
			"user_id", user.UserId.Id,
			"device_id", user.UserId.DeviceId,
			"error", err,
		)
		return err
	}
	slog.Info("join conversation done",
		"method", "JoinConversation",
		"conversation_id", convId,
		"user_id", user.UserId.Id,
		"device_id", user.UserId.DeviceId,
		"cost", time.Since(start),
	)
	return nil
}

func (s *MiddlewareLogging) LeaveConversation(convId string, userId common.UserId) error {
	start := time.Now()
	err := s.Server.LeaveConversation(convId, userId)
	if err != nil {
		slog.Error("leave conversation failed",
			"method", "LeaveConversation",
			"conversation_id", convId,
			"user_id", userId.Id,
			"device_id", userId.DeviceId,
			"error", err,
		)
		return err
	}
	slog.Info("leave conversation done",
		"method", "LeaveConversation",
		"conversation_id", convId,
		"user_id", userId.Id,
		"device_id", userId.DeviceId,
		"cost", time.Since(start),
	)
	return nil
}

func (s *MiddlewareLogging) SendMessage(convId string, userId common.UserId, msgType common.MessageType, payload string) error {
	start := time.Now()
	err := s.Server.SendMessage(convId, userId, msgType, payload)
	if err != nil {
		slog.Error("send message failed",
			"method", "SendMessage",
			"conversation_id", convId,
			"user_id", userId.Id,
			"device_id", userId.DeviceId,
			"msg_type", msgType,
			"payload_len", len(payload),
			"error", err,
		)
		return err
	}
	slog.Info("send message done",
		"method", "SendMessage",
		"conversation_id", convId,
		"user_id", userId.Id,
		"device_id", userId.DeviceId,
		"msg_type", msgType,
		"payload_len", len(payload),
		"cost", time.Since(start),
	)
	return nil
}

func (s *MiddlewareLogging) GetMessages(convId string, seq int) ([]common.Message, error) {
	start := time.Now()
	messages, err := s.Server.GetMessages(convId, seq)
	if err != nil {
		slog.Error("get messages failed",
			"method", "GetMessages",
			"conversation_id", convId,
			"seq", seq,
			"error", err,
		)
		return messages, err
	}
	slog.Info("get messages done",
		"method", "GetMessages",
		"conversation_id", convId,
		"seq", seq,
		"message_count", len(messages),
		"cost", time.Since(start),
	)
	return messages, nil
}
