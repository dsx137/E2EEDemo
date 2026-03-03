package server

import (
	"github.com/dsx137/e2ee_demo/internal/common"
)

type Server interface {
	Subscribe(userId common.UserId) (<-chan common.NotificationEnvelop, error)
	Unsubscribe(userId common.UserId)
	CreateConversation(id string) error
	DeleteConversation(id string)
	JoinConversation(convId string, user common.User) error
	LeaveConversation(convId string, userId common.UserId) error
	SendMessage(convId string, userId common.UserId, msgType common.MessageType, payload string) error
	GetMessages(convId string, seq int) ([]common.Message, error)
}
