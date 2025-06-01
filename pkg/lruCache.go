package pkg

import (
	"container/list"
	"context"
	"errors"
	"homework_4/internal/models"
	"homework_4/internal/utils"
	"sync"
)

type LRUCache struct {
	capacity int
	elements map[string]*list.Element
	lists    *list.List
	mu       sync.Mutex
}

func (c *LRUCache) Get(ctx context.Context, key string) (any, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		c.mu.Lock()
		defer c.mu.Unlock()

		var err error
		var user *models.User

		elem, exist := c.elements[key]

		user, err = utils.ConvertAnytoUser(elem.Value)

		if exist {
			c.lists.MoveToFront(elem)

			return user.Value, err
		}

		return nil, errors.New("not found")
	}
}

func (c *LRUCache) Set(ctx context.Context, key string, value any) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		c.mu.Lock()
		defer c.mu.Unlock()

		var err error
		var user *models.User

		if elem, exist := c.elements[key]; exist {
			user, err = utils.ConvertAnytoUser(elem.Value)
			user.Value = value

			c.lists.MoveToFront(elem)
		}

		if len(c.elements) >= c.capacity {
			old := c.lists.Back()
			if old != nil {
				user, err = utils.ConvertAnytoUser(old.Value)

				delete(c.elements, user.Key)
				c.lists.Remove(old)
			}
		}

		newElem := c.lists.PushFront(&models.User{Key: key, Value: value})
		c.elements[key] = newElem

		return err
	}
}

func NewLRUCache(cap int) *LRUCache {
	return &LRUCache{
		capacity: cap,
		elements: make(map[string]*list.Element),
		lists:    list.New(),
	}
}
