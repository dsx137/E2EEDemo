package client

import (
	"context"
	"sync"

	"github.com/dsx137/e2ee_demo/internal/common"
	"github.com/dsx137/e2ee_demo/pkg/client/subscriber"
	"github.com/dsx137/e2ee_demo/pkg/server"
)

type Impl struct {
	server server.Server
	user   common.User

	cancel      context.CancelFunc
	unsubscribe func()
	closeOnce   sync.Once
	component   *subscriber.Component
}

func NewImpl(s server.Server, user common.User) *Impl {
	return &Impl{
		server: s,
		user:   user,
	}
}

func (c *Impl) User() common.User {
	return c.user
}

func (c *Impl) Server() server.Server {
	return c.server
}

func (c *Impl) Close() {
	c.closeOnce.Do(func() {
		if c.cancel != nil {
			c.cancel()
		}
		if c.unsubscribe != nil {
			c.unsubscribe()
		}
	})
}

func (c *Impl) setSubscriber(component *subscriber.Component, cancel context.CancelFunc, unsubscribe func()) {
	c.component = component
	c.cancel = cancel
	c.unsubscribe = unsubscribe
}

func (c *Impl) subscriberComponent() *subscriber.Component {
	return c.component
}

func (c *Impl) CreateConversation(convId string) error {
	return c.server.CreateConversation(convId)
}

func (c *Impl) JoinConversation(convId string) error {
	return c.server.JoinConversation(convId, c.user)
}

func (c *Impl) LeaveConversation(convId string) error {
	return c.server.LeaveConversation(convId, c.user.UserId)
}

func (c *Impl) SendMessage(convId string, msgType common.MessageType, payload string) error {
	return c.server.SendMessage(convId, c.user.UserId, msgType, payload)
}

func (c *Impl) SendTextMessage(convId string, payload string) error {
	return c.SendMessage(convId, common.MessageTypeText, payload)
}

func (c *Impl) GetMessages(convId string, seq int) ([]common.Message, error) {
	return c.server.GetMessages(convId, seq)
}
