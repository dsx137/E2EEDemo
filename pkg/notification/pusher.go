package notification

import (
	"errors"
	"fmt"

	"github.com/dsx137/e2ee_demo/pkg/common"
	"github.com/dsx137/e2ee_demo/pkg/util"
	"github.com/dsx137/gg-kit/pkg/ggkit"
)

var (
	ErrUserAlreadySubscribed = errors.New("user already subscribed")
	ErrNotificationDropped   = errors.New("notification dropped")
)

type Pusher struct {
	keyedLocker ggkit.KeyedLocker[common.UserId]
	subscribers *ggkit.SyncMap[common.UserId, chan Envelop]
}

func NewPusher() *Pusher {
	return &Pusher{
		keyedLocker: ggkit.NewMapKeyedLocker[common.UserId](),
		subscribers: ggkit.NewSyncMap[common.UserId, chan Envelop](),
	}
}

func (p *Pusher) Subscribe(userId common.UserId) (<-chan Envelop, error) {
	unlock := p.keyedLocker.Lock(userId)
	defer unlock()

	if _, exists := p.subscribers.Load(userId); exists {
		return nil, ErrUserAlreadySubscribed
	}

	ch := make(chan Envelop, 100)
	p.subscribers.Store(userId, ch)
	return ch, nil
}

func (p *Pusher) Unsubscribe(userId common.UserId) {
	unlock := p.keyedLocker.Lock(userId)
	defer unlock()

	ch, exists := p.subscribers.Load(userId)
	if !exists {
		return
	}

	p.subscribers.Delete(userId)
	close(ch)
}

func (p *Pusher) Push(userIds []common.UserId, notif Envelop) error {
	droppedUsers := make([]common.UserId, 0)
	userIds = util.Deduplicate(userIds)
	for _, userId := range userIds {
		unlock := p.keyedLocker.RLock(userId)
		ch, exists := p.subscribers.Load(userId)
		if !exists {
			unlock()
			continue
		}

		select {
		case ch <- notif:
		default:
			droppedUsers = append(droppedUsers, userId)
		}
		unlock()
	}

	if len(droppedUsers) > 0 {
		return fmt.Errorf("%w: %v", ErrNotificationDropped, droppedUsers)
	}

	return nil
}
