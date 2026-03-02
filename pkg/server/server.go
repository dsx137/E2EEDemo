package server

import (
	"github.com/dsx137/e2ee_demo/pkg/common"
	"github.com/dsx137/e2ee_demo/pkg/storer"
)

type Server struct {
	storer *storer.Storer
}

func NewServer() *Server {
	return &Server{
		storer: storer.NewStorer(),
	}
}

func (s *Server) CreateConversation(id string) error {
	return s.storer.Conversation().Create(id)
}

func (s *Server) DeleteConversation(id string) {
	s.storer.Conversation().Delete(id)
}

func (s *Server) JoinConversation(conversationId string, user common.User) error {
	return s.storer.Conversation().Join(conversationId, user)
}

func (s *Server) LeaveConversation(conversationId string, userId common.UserId) error {
	return s.storer.Conversation().Leave(conversationId, userId)
}

func (s *Server) SendMessage(conversationId string, userId common.UserId, msgType common.MessageType, payload string) error {
	return s.storer.Conversation().AppendMessage(conversationId, userId, msgType, payload)
}

func (s *Server) GetMessages(conversationId string, sequence int) ([]common.Message, error) {
	return s.storer.Conversation().GetMessages(conversationId, sequence)
}
