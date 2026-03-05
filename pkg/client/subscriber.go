package client

import (
	"context"

	"github.com/dsx137/e2ee_demo/pkg/client/subscriber"
)

type subscriberBinder interface {
	bindSubscriber(component *subscriber.Component)
}

type subscriberProvider interface {
	subscriberComponent() *subscriber.Component
}

type subscriberOwner interface {
	subscriberProvider
	setSubscriber(component *subscriber.Component, cancel context.CancelFunc, unsubscribe func())
}

func WithSubscriber(c Client) (Client, error) {
	owner, ok := c.(subscriberOwner)
	if !ok {
		return nil, ErrUnsupportedSubscriberBase
	}

	if owner.subscriberComponent() != nil {
		return c, nil
	}

	userId := c.User().UserId
	notifyCh, err := c.Server().Subscribe(userId)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	component := subscriber.New(notifyCh)
	if binder, ok := c.(subscriberBinder); ok {
		binder.bindSubscriber(component)
	}

	owner.setSubscriber(component, cancel, func() { c.Server().Unsubscribe(userId) })
	go component.Listen(ctx)
	return c, nil
}
