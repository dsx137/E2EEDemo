package server

import (
	"github.com/dsx137/e2ee_demo/pkg/common"
	"github.com/dsx137/e2ee_demo/pkg/notification"
	"github.com/dsx137/e2ee_demo/pkg/storer"
)

type Server struct {
	storer *storer.Storer
	pusher *notification.Pusher
}

func NewServer() *Server {
	return &Server{
		storer: storer.NewStorer(),
		pusher: notification.NewPusher(),
	}
}

func (s *Server) Subscribe(userId common.UserId) (<-chan notification.Notification, error) {
	return s.pusher.Subscribe(userId)
}

func (s *Server) Unsubscribe(userId common.UserId) {
	s.pusher.Unsubscribe(userId)
}

func (s *Server) CreateConversation(id string) error {
	return s.storer.Conversation().Create(id)
}

func (s *Server) DeleteConversation(id string) {
	s.storer.Conversation().Delete(id)
}

func (s *Server) JoinConversation(convId string, user common.User) error {
	return s.storer.Conversation().Join(convId, user)
}

func (s *Server) LeaveConversation(convId string, userId common.UserId) error {
	return s.storer.Conversation().Leave(convId, userId)
}

func (s *Server) SendMessage(convId string, userId common.UserId, msgType common.MessageType, payload string) error {
	err := s.storer.Conversation().AppendMessage(convId, userId, msgType, payload)
	if err != nil {
		return err
	}

	members, err := s.storer.Conversation().GetMembers(convId)
	if err != nil {
		return err
	}

	notif, err := notification.MakeNotificationMsg(convId)
	if err != nil {
		return err
	}

	err = s.pusher.Push(members, notif)
	if err != nil {

	}

	return nil
}

func (s *Server) GetMessages(convId string, seq int) ([]common.Message, error) {
	return s.storer.Conversation().GetMessages(convId, seq)
}
