package pkg

import (
	"container/list"
	"context"
	"errors"
	"homework_4/internal/models"
	"sync"
)

type LRUCache struct {
	capacity int
	elements map[string]*list.Element
	lists    *list.List
	mu       sync.Mutex
}

func (c *LRUCache) Get(ctx context.Context, key string) (any, error) {
	ch := make(chan struct{}, 1)
	var err error

	c.mu.Lock()

	elem, exist := c.elements[key]

	user, ok := elem.Value.(*models.User)
	if !ok {
		err = errors.New("failed to convert any to User{}")
	}

	c.mu.Unlock()

	ch <- struct{}{}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-ch:
		if exist {
			c.lists.MoveToFront(elem)

			return user.Value, err
		}

		return nil, errors.New("not found")
	}
}

func (c *LRUCache) Set(ctx context.Context, key string, value any) error {
	ch := make(chan struct{}, 1)
	var err error

	c.mu.Lock()

	if elem, exist := c.elements[key]; exist {
		user, ok := elem.Value.(*models.User)
		if !ok {
			err = errors.New("failed to convert any to User{}")
		}
		user.Value = value

		c.lists.MoveToFront(elem)
	}

	if len(c.elements) >= c.capacity {
		old := c.lists.Back()
		if old != nil {
			user, ok := old.Value.(*models.User)
			if !ok {
				err = errors.New("failed to convert any to User{}")
			}

			delete(c.elements, user.Key)
			c.lists.Remove(old)
		}
	}

	newElem := c.lists.PushFront(&models.User{Key: key, Value: value})
	c.elements[key] = newElem
	c.mu.Unlock()

	ch <- struct{}{}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-ch:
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
