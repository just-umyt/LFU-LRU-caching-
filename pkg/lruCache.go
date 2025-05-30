package pkg

import (
	"context"
	"errors"
	"homework_4/internal/models"
	"sync"
)

type LRUCache struct {
	Capacity int
	elements []models.User
	mu       sync.Mutex
}

func (c *LRUCache) Get(ctx context.Context, key string) (any, error) {
	//TODO implement me
	ch := make(chan struct{}, 1)

	var val any

	c.mu.Lock()
	for i, u := range c.elements {
		if u.Key == key {
			val = u.Value

			firstEl := c.elements[0]
			c.elements[0], c.elements[i] = u, firstEl
		}
	}
	c.mu.Unlock()

	ch <- struct{}{}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-ch:
		if val == nil {
			return nil, errors.New("not found")
		}

		return val, nil
	}
}

func (c *LRUCache) Set(ctx context.Context, key string, value any) error {
	//TODO implement me
	ch := make(chan struct{}, 1)

	newUser := models.User{
		Key:   key,
		Value: value,
	}

	c.mu.Lock()
	if c.Capacity > len(c.elements) {
		i, cont := contains(c.elements, key)
		if cont {
			c.elements[i].Value = value
		} else {
			c.elements = append([]models.User{newUser}, c.elements...)
		}
	} else {
		c.elements = c.elements[:len(c.elements)-1]
		c.elements = append([]models.User{newUser}, c.elements...)
	}
	c.mu.Unlock()

	ch <- struct{}{}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-ch:
		return nil
	}
}

func NewLRUCache() *LRUCache {
	return &LRUCache{}
}

func contains(list []models.User, key string) (int, bool) {
	for i, e := range list {
		if key == e.Key {
			return i, true
		}
	}

	return -1, false
}
