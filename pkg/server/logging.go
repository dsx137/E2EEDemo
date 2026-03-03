package server

import (
	"time"

	"github.com/dsx137/e2ee_demo/pkg/common"
	"github.com/dsx137/e2ee_demo/pkg/notification"
	"github.com/sirupsen/logrus"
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

func (s *MiddlewareLogging) Subscribe(userId common.UserId) (<-chan notification.Envelop, error) {
	start := time.Now()
	ch, err := s.Server.Subscribe(userId)
	if err != nil {
		logrus.WithError(err).WithFields(logrus.Fields{
			"method":    "Subscribe",
			"user_id":   userId.Id,
			"device_id": userId.DeviceId,
		}).Error("server subscribe failed")
	}
	logrus.WithFields(logrus.Fields{
		"method":    "Subscribe",
		"user_id":   userId.Id,
		"device_id": userId.DeviceId,
		"cost":      time.Since(start),
	}).Info("server subscribe done")
	return ch, err
}

func (s *MiddlewareLogging) Unsubscribe(userId common.UserId) {
	start := time.Now()
	s.Server.Unsubscribe(userId)
	logrus.WithFields(logrus.Fields{
		"method":    "Unsubscribe",
		"user_id":   userId.Id,
		"device_id": userId.DeviceId,
		"cost":      time.Since(start),
	}).Info("server unsubscribe done")
}

func (s *MiddlewareLogging) CreateConversation(id string) error {
	start := time.Now()
	err := s.Server.CreateConversation(id)
	if err != nil {
		logrus.WithError(err).WithFields(logrus.Fields{
			"method":          "CreateConversation",
			"conversation_id": id,
		}).Error("create conversation failed")
	}
	logrus.WithFields(logrus.Fields{
		"method":          "CreateConversation",
		"conversation_id": id,
		"cost":            time.Since(start),
	}).Info("create conversation done")
	return err
}

func (s *MiddlewareLogging) DeleteConversation(id string) {
	start := time.Now()
	s.Server.DeleteConversation(id)
	logrus.WithFields(logrus.Fields{
		"method":          "DeleteConversation",
		"conversation_id": id,
		"cost":            time.Since(start),
	}).Info("delete conversation done")
}

func (s *MiddlewareLogging) JoinConversation(convId string, user common.User) error {
	start := time.Now()
	err := s.Server.JoinConversation(convId, user)
	if err != nil {
		logrus.WithError(err).WithFields(logrus.Fields{
			"method":          "JoinConversation",
			"conversation_id": convId,
			"user_id":         user.UserId.Id,
			"device_id":       user.UserId.DeviceId,
		}).Error("join conversation failed")
	}
	logrus.WithFields(logrus.Fields{
		"method":          "JoinConversation",
		"conversation_id": convId,
		"user_id":         user.UserId.Id,
		"device_id":       user.UserId.DeviceId,
		"cost":            time.Since(start),
	}).Info("join conversation done")
	return err
}

func (s *MiddlewareLogging) LeaveConversation(convId string, userId common.UserId) error {
	start := time.Now()
	err := s.Server.LeaveConversation(convId, userId)
	if err != nil {
		logrus.WithError(err).WithFields(logrus.Fields{
			"method":          "LeaveConversation",
			"conversation_id": convId,
			"user_id":         userId.Id,
			"device_id":       userId.DeviceId,
		}).Error("leave conversation failed")
	}
	logrus.WithFields(logrus.Fields{
		"method":          "LeaveConversation",
		"conversation_id": convId,
		"user_id":         userId.Id,
		"device_id":       userId.DeviceId,
		"cost":            time.Since(start),
	}).Info("leave conversation done")
	return err
}

func (s *MiddlewareLogging) SendMessage(convId string, userId common.UserId, msgType common.MessageType, payload string) error {
	start := time.Now()
	err := s.Server.SendMessage(convId, userId, msgType, payload)
	if err != nil {
		logrus.WithError(err).WithFields(logrus.Fields{
			"method":          "SendMessage",
			"conversation_id": convId,
			"user_id":         userId.Id,
			"device_id":       userId.DeviceId,
			"msg_type":        msgType,
			"payload_len":     len(payload),
		}).Error("send message failed")
	}
	logrus.WithFields(logrus.Fields{
		"method":          "SendMessage",
		"conversation_id": convId,
		"user_id":         userId.Id,
		"device_id":       userId.DeviceId,
		"msg_type":        msgType,
		"payload_len":     len(payload),
		"cost":            time.Since(start),
	}).Info("send message done")
	return err
}

func (s *MiddlewareLogging) GetMessages(convId string, seq int) ([]common.Message, error) {
	start := time.Now()
	messages, err := s.Server.GetMessages(convId, seq)
	if err != nil {
		logrus.WithError(err).WithFields(logrus.Fields{
			"method":          "GetMessages",
			"conversation_id": convId,
			"seq":             seq,
		}).Error("get messages failed")
	}
	logrus.WithFields(logrus.Fields{
		"method":          "GetMessages",
		"conversation_id": convId,
		"seq":             seq,
		"message_count":   len(messages),
		"cost":            time.Since(start),
	}).Info("get messages done")
	return messages, err
}
