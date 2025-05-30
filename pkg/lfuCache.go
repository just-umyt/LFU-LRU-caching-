package pkg

import (
	"context"
	"errors"
	"fmt"
	"homework_4/internal/models"
	"slices"
	"sync"
)

type LFUCache struct {
	Capacity int
	elements []models.User
	mu       sync.Mutex
}

func (c *LFUCache) Get(ctx context.Context, key string) (any, error) {
	//TODO implement me
	ch := make(chan struct{}, 1)

	var val any

	c.mu.Lock()
	for i, u := range c.elements {
		if u.Key == key {
			val = u.Value

			c.elements[i].Counter++
		}
	}
	c.mu.Unlock()

	fmt.Println(c.elements)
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

func (c *LFUCache) Set(ctx context.Context, key string, value any) error {
	//TODO implement me
	ch := make(chan struct{}, 1)

	newUser := models.User{
		Key:     key,
		Value:   value,
		Counter: 1,
	}

	c.mu.Lock()
	if c.Capacity > len(c.elements) {
		i, cont := contains(c.elements, key)
		if cont {
			c.elements[i].Value = value
			c.elements[i].Counter = 1
		} else {
			c.elements = append([]models.User{newUser}, c.elements...)
		}
	} else {
		ind := min(c.elements)
		c.elements = slices.Delete(c.elements, ind, ind+1)
		c.elements = append([]models.User{newUser}, c.elements...)
	}
	c.mu.Unlock()

	fmt.Println(c.elements)
	ch <- struct{}{}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-ch:
		return nil
	}
}

func NewLFUCache() *LFUCache {
	return &LFUCache{}
}

func min(list []models.User) int {
	var ind int
	min := list[0].Counter

	for i, u := range list {
		if min >= u.Counter {
			ind = i
			min = u.Counter
		}
	}

	return ind
}
