package storer

import (
	"errors"
	"slices"

	"github.com/dsx137/e2ee_demo/pkg/common"
	"github.com/dsx137/gg-kit/pkg/ggkit"
)

var (
	ErrConversationNotFound                = errors.New("conversation not found")
	ErrConversationAlreadyExists           = errors.New("conversation already exists")
	ErrConversationMemberNotFound          = errors.New("conversation member not found")
	ErrConversationMemberAlreadyExists     = errors.New("conversation member already exists")
	ErrConversationMemberNotInConversation = errors.New("conversation member not in conversation")
)

type Conversation struct {
	keyedLocker     ggkit.KeyedLocker[string]
	conversationMap *ggkit.SyncMap[string, *common.Conversation]
}

func NewConversation() *Conversation {
	return &Conversation{
		keyedLocker:     ggkit.NewMapKeyedLocker[string](),
		conversationMap: ggkit.NewSyncMap[string, *common.Conversation](),
	}
}

func (s *Conversation) Create(id string) error {
	if _, ok := s.conversationMap.Load(id); ok {
		return ErrConversationAlreadyExists
	}
	conversation := common.NewConversation(id)
	s.conversationMap.Store(conversation.Id, conversation)
	return nil
}

func (s *Conversation) Delete(id string) {
	s.conversationMap.Delete(id)
}

func (s *Conversation) Join(conversationId string, user common.User) error {
	conversation, ok := s.conversationMap.Load(conversationId)
	if !ok {
		return ErrConversationNotFound
	}

	l := s.keyedLocker.Locker(conversationId)
	defer l.Unlock()

	if slices.Contains(conversation.Members, user.UserId) {
		return ErrConversationMemberAlreadyExists
	}
	conversation.Members = append(conversation.Members, user.UserId)
	return nil
}

func (s *Conversation) Leave(conversationId string, userId common.UserId) error {
	conversation, ok := s.conversationMap.Load(conversationId)
	if !ok {
		return ErrConversationNotFound
	}

	l := s.keyedLocker.Locker(conversationId)
	defer l.Unlock()

	if !slices.Contains(conversation.Members, userId) {
		return ErrConversationMemberNotFound
	}
	slices.DeleteFunc(conversation.Members, func(id common.UserId) bool {
		return id == userId
	})
	return nil
}

func (s *Conversation) GetMembers(conversationId string) ([]common.UserId, error) {
	conversation, ok := s.conversationMap.Load(conversationId)
	if !ok {
		return nil, ErrConversationNotFound
	}

	l := s.keyedLocker.RLocker(conversationId)
	defer l.Unlock()

	return conversation.Members, nil
}

func (s *Conversation) AppendMessage(conversationId string, userId common.UserId, msgType common.MessageType, payload string) error {
	conversation, ok := s.conversationMap.Load(conversationId)
	if !ok {
		return ErrConversationNotFound
	}

	l := s.keyedLocker.Locker(conversationId)
	defer l.Unlock()

	if !slices.Contains(conversation.Members, userId) {
		return ErrConversationMemberNotFound
	}

	conversation.Messages = append(conversation.Messages, common.MakeMessage(len(conversation.Messages)+1, userId, msgType, payload))
	return nil
}

func (s *Conversation) GetMessages(conversationId string, sequence int) ([]common.Message, error) {
	conversation, ok := s.conversationMap.Load(conversationId)
	if !ok {
		return nil, ErrConversationNotFound
	}

	l := s.keyedLocker.RLocker(conversationId)
	defer l.Unlock()

	return conversation.Messages[sequence:], nil
}
