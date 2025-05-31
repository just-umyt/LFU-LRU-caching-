package pkg

import (
	"container/list"
	"context"
	"errors"
	"fmt"
	"homework_4/internal/models"
	"homework_4/internal/utils"
	"sync"
)

type LFUCache struct {
	capacity     int
	list         map[int]*list.List
	elements     map[string]*list.Element
	frequency    map[string]int
	minFrequency int
	mu           sync.Mutex
}

func (c *LFUCache) Get(ctx context.Context, key string) (any, error) {
	ch := make(chan struct{}, 1)
	var err error

	c.mu.Lock()

	var user *models.User

	elem, exist := c.elements[key]
	if exist {
		user, err = utils.ConvertAnytoUser(elem.Value)

		freq := c.frequency[key]

		c.list[freq].Remove(elem)

		_, ok := c.list[freq+1]
		if !ok {
			c.list[freq+1] = list.New()
		}

		newElem := c.list[freq+1].PushFront(user)

		c.elements[key] = newElem

		c.frequency[key] += 1

		minFreq := c.frequency[key]
		for _, e := range c.frequency {
			if e < minFreq {
				minFreq = e
			}
		}

		c.minFrequency = minFreq
	}

	c.mu.Unlock()

	fmt.Println()
	ch <- struct{}{}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-ch:
		if exist {
			return user.Value, err
		}

		return nil, errors.New("not found")
	}
}

func (c *LFUCache) Set(ctx context.Context, key string, value any) error {
	ch := make(chan struct{}, 1)
	var user *models.User
	var err error

	c.mu.Lock()

	elem, exist := c.elements[key]
	if exist {
		user, err = utils.ConvertAnytoUser(elem.Value)

		user.Value = value

		freq := c.frequency[key]

		c.list[freq].Remove(elem)
		c.elements[key] = c.list[1].PushFront(&user)

		c.minFrequency = 1
	}

	if len(c.elements) >= c.capacity {
		old := c.list[c.minFrequency].Back()
		if old != nil {
			user, err = utils.ConvertAnytoUser(old.Value)

			delete(c.elements, user.Key)
			delete(c.frequency, user.Key)
			c.list[c.minFrequency].Remove(old)
		}
	}

	_, ok := c.list[1]
	if !ok {
		newList := list.New()
		c.list[1] = newList
	}

	newElem := c.list[1].PushFront(&models.User{Key: key, Value: value})
	c.elements[key] = newElem
	c.frequency[key] = 1

	c.mu.Unlock()

	fmt.Println()
	ch <- struct{}{}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-ch:
		return err
	}
}

func NewLFUCache(cap int) *LFUCache {
	return &LFUCache{
		capacity:     cap,
		list:         make(map[int]*list.List),
		elements:     make(map[string]*list.Element),
		frequency:    make(map[string]int),
		minFrequency: 1,
	}
}
