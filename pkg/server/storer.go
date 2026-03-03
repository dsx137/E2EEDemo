package server

import (
	"errors"
	"slices"

	"github.com/dsx137/e2ee_demo/internal/common"
	"github.com/dsx137/gg-kit/pkg/ggkit"
)

type Storer struct {
	conversation *Conversation
}

func NewStorer() *Storer {
	return &Storer{
		conversation: NewConversation(),
	}
}

func (s *Storer) Conversation() *Conversation {
	return s.conversation
}

/////////////////////////////////////////////////////////////////////////////////

var (
	ErrConversationNotFound            = errors.New("conversation not found")
	ErrConversationAlreadyExists       = errors.New("conversation already exists")
	ErrConversationMemberNotFound      = errors.New("conversation member not found")
	ErrConversationMemberAlreadyExists = errors.New("conversation member already exists")
	ErrConversationInvalidSeq          = errors.New("conversation invalid sequence")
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
	unlock := s.keyedLocker.Lock(id)
	defer unlock()

	if _, ok := s.conversationMap.Load(id); ok {
		return ErrConversationAlreadyExists
	}
	conversation := common.NewConversation(id)
	s.conversationMap.Store(conversation.Id, conversation)
	return nil
}

func (s *Conversation) Delete(id string) {
	unlock := s.keyedLocker.Lock(id)
	defer unlock()

	s.conversationMap.Delete(id)
}

func (s *Conversation) Join(convId string, user common.User) error {
	unlock := s.keyedLocker.Lock(convId)
	defer unlock()

	conversation, ok := s.conversationMap.Load(convId)
	if !ok {
		return ErrConversationNotFound
	}

	if slices.Contains(conversation.Members, user.UserId) {
		return ErrConversationMemberAlreadyExists
	}
	conversation.Members = append(conversation.Members, user.UserId)
	return nil
}

func (s *Conversation) Leave(convId string, userId common.UserId) error {
	unlock := s.keyedLocker.Lock(convId)
	defer unlock()

	conv, ok := s.conversationMap.Load(convId)
	if !ok {
		return ErrConversationNotFound
	}

	if !slices.Contains(conv.Members, userId) {
		return ErrConversationMemberNotFound
	}
	conv.Members = slices.DeleteFunc(conv.Members, func(id common.UserId) bool {
		return id == userId
	})
	return nil
}

func (s *Conversation) GetMembers(convId string) ([]common.UserId, error) {
	unlock := s.keyedLocker.RLock(convId)
	defer unlock()

	conv, ok := s.conversationMap.Load(convId)
	if !ok {
		return nil, ErrConversationNotFound
	}

	return slices.Clone(conv.Members), nil
}

func (s *Conversation) AppendMessage(convId string, userId common.UserId, msgType common.MessageType, payload string) error {
	unlock := s.keyedLocker.Lock(convId)
	defer unlock()

	conv, ok := s.conversationMap.Load(convId)
	if !ok {
		return ErrConversationNotFound
	}

	if !slices.Contains(conv.Members, userId) {
		return ErrConversationMemberNotFound
	}

	message := common.MakeMessage(len(conv.Messages)+1, userId, msgType, payload)
	conv.Messages = append(conv.Messages, message)
	return nil
}

func (s *Conversation) GetMessages(convId string, seq int) ([]common.Message, error) {
	unlock := s.keyedLocker.RLock(convId)
	defer unlock()

	conv, ok := s.conversationMap.Load(convId)
	if !ok {
		return nil, ErrConversationNotFound
	}
	if seq < 0 || seq > len(conv.Messages) {
		return nil, ErrConversationInvalidSeq
	}

	return slices.Clone(conv.Messages[seq:]), nil
}
