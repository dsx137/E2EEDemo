package server

import (
	"github.com/dsx137/e2ee_demo/internal/common"
	"github.com/dsx137/e2ee_demo/pkg/server/pusher"
	"github.com/dsx137/e2ee_demo/pkg/server/storer"
)

type Impl struct {
	storer *storer.Storer
	pusher *pusher.Pusher
}

func NewImpl() *Impl {
	return &Impl{
		storer: storer.NewStorer(),
		pusher: pusher.NewPusher(),
	}
}

func (s *Impl) Subscribe(userId common.UserId) (<-chan common.NotificationEnvelop, error) {
	return s.pusher.Subscribe(userId)
}

func (s *Impl) Unsubscribe(userId common.UserId) {
	s.pusher.Unsubscribe(userId)
}

func (s *Impl) CreateConversation(id string) error {
	return s.storer.Conversation().Create(id)
}

func (s *Impl) DeleteConversation(id string) {
	s.storer.Conversation().Delete(id)
}

func (s *Impl) JoinConversation(convId string, user common.User) error {
	return s.storer.Conversation().Join(convId, user)
}

func (s *Impl) LeaveConversation(convId string, userId common.UserId) error {
	return s.storer.Conversation().Leave(convId, userId)
}

func (s *Impl) SendMessage(convId string, userId common.UserId, msgType common.MessageType, payload string) error {
	err := s.storer.Conversation().AppendMessage(convId, userId, msgType, payload)
	if err != nil {
		return err
	}

	members, err := s.storer.Conversation().GetMembers(convId)
	if err != nil {
		return err
	}

	notif, err := common.MakeNotificationMsg(convId)
	if err != nil {
		return err
	}

	err = s.pusher.Push(members, notif)
	if err != nil {
		return err
	}

	return nil
}

func (s *Impl) GetMessages(convId string, seq int) ([]common.Message, error) {
	return s.storer.Conversation().GetMessages(convId, seq)
}
