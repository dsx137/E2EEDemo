package client

import (
	"errors"

	"github.com/dsx137/e2ee_demo/internal/common"
	"github.com/dsx137/e2ee_demo/internal/util"
	"github.com/dsx137/e2ee_demo/pkg/server"
)

var (
	ErrNotificationChannelClosed = errors.New("notification channel closed")
	ErrUnexpectedNotification    = errors.New("unexpected notification type")
	ErrMsgNotificationDropped    = errors.New("msg notification dropped")
	ErrDeviceNotificationDropped = errors.New("device notification dropped")
	ErrUnsupportedSubscriberBase = errors.New("unsupported subscriber base")
)

type Middleware = func(client Client) (Client, error)

func New(impl Client, middlewares ...Middleware) (Client, error) {
	return util.Sandwich[Client](impl, middlewares...)
}

type Client interface {
	User() common.User
	Server() server.Server
	Close()

	CreateConversation(convId string) error
	JoinConversation(convId string) error
	LeaveConversation(convId string) error
	SendMessage(convId string, msgType common.MessageType, payload string) error
	SendTextMessage(convId string, payload string) error
	GetMessages(convId string, seq int) ([]common.Message, error)
}
