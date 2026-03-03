package server

import (
	"log"
	"time"

	"github.com/dsx137/e2ee_demo/pkg/common"
	"github.com/dsx137/e2ee_demo/pkg/notification"
)

type LoggingMiddleware struct {
	next Server
}

func WithLogging(next Server) Server {
	return &LoggingMiddleware{
		next: next,
	}
}

func (s *LoggingMiddleware) Subscribe(userId common.UserId) (<-chan notification.Notification, error) {
	start := time.Now()
	ch, err := s.next.Subscribe(userId)
	log.Printf("server.Subscribe user_id=%s device_id=%s err=%v cost=%s", userId.Id, userId.DeviceId, err, time.Since(start))
	return ch, err
}
func (s *LoggingMiddleware) Unsubscribe(userId common.UserId) {
	start := time.Now()
	s.next.Unsubscribe(userId)
	log.Printf("server.Unsubscribe user_id=%s device_id=%s cost=%s", userId.Id, userId.DeviceId, time.Since(start))
}
func (s *LoggingMiddleware) CreateConversation(id string) error {
	start := time.Now()
	err := s.next.CreateConversation(id)
	log.Printf("server.CreateConversation conversation_id=%s err=%v cost=%s", id, err, time.Since(start))
	return err
}
func (s *LoggingMiddleware) DeleteConversation(id string) {
	start := time.Now()
	s.next.DeleteConversation(id)
	log.Printf("server.DeleteConversation conversation_id=%s cost=%s", id, time.Since(start))
}
func (s *LoggingMiddleware) JoinConversation(convId string, user common.User) error {
	start := time.Now()
	err := s.next.JoinConversation(convId, user)
	log.Printf("server.JoinConversation conversation_id=%s user_id=%s device_id=%s err=%v cost=%s", convId, user.UserId.Id, user.UserId.DeviceId, err, time.Since(start))
	return err
}
func (s *LoggingMiddleware) LeaveConversation(convId string, userId common.UserId) error {
	start := time.Now()
	err := s.next.LeaveConversation(convId, userId)
	log.Printf("server.LeaveConversation conversation_id=%s user_id=%s device_id=%s err=%v cost=%s", convId, userId.Id, userId.DeviceId, err, time.Since(start))
	return err
}
func (s *LoggingMiddleware) SendMessage(convId string, userId common.UserId, msgType common.MessageType, payload string) error {
	start := time.Now()
	err := s.next.SendMessage(convId, userId, msgType, payload)
	log.Printf("server.SendMessage conversation_id=%s user_id=%s device_id=%s msg_type=%s payload_len=%d err=%v cost=%s", convId, userId.Id, userId.DeviceId, msgType, len(payload), err, time.Since(start))
	return err
}
func (s *LoggingMiddleware) GetMessages(convId string, seq int) ([]common.Message, error) {
	start := time.Now()
	messages, err := s.next.GetMessages(convId, seq)
	log.Printf("server.GetMessages conversation_id=%s seq=%d message_count=%d err=%v cost=%s", convId, seq, len(messages), err, time.Since(start))
	return messages, err
}
