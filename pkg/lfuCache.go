package pkg

import (
	"container/list"
	"context"
	"errors"
	"homework_4/internal/models"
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

	var res *models.User

	elem, exist := c.elements[key]
	if exist {
		freq := c.frequency[key]

		c.frequency[key]++

		c.list[freq].Remove(elem)

		l, ok := c.list[freq+1]
		if !ok {
			newList := list.New()
			c.list[freq+1] = newList
			l = newList
		}

		l.PushFront(elem)

		minFreq := c.frequency[key]
		for _, e := range c.frequency {
			if e < minFreq {
				minFreq = e
			}
		}
		c.minFrequency = minFreq

		res, ok = elem.Value.(*models.User)
		if !ok {
			res = nil
			err = errors.New("failed to convert any to User{}")
		}
	}

	c.mu.Unlock()

	ch <- struct{}{}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-ch:
		if exist {
			return res.Value, err
		}

		return nil, errors.New("not found")
	}
}

func (c *LFUCache) Set(ctx context.Context, key string, value any) error {
	ch := make(chan struct{}, 1)
	var err error

	c.mu.Lock()

	elem, ok := c.elements[key]
	if ok {
		user, ok := elem.Value.(*models.User)
		if !ok {
			err = errors.New("failed to convert any to User{}")
		}
		user.Value = value
		freq := c.frequency[key]
		c.list[freq].Remove(elem)
		c.list[freq+1].PushFront(elem)

		minFreq := c.frequency[key]
		for _, e := range c.frequency {
			if e < minFreq {
				minFreq = e
			}
		}
		c.minFrequency = minFreq
	}

	if len(c.elements) >= c.capacity {
		old := c.list[c.minFrequency].Back()
		if old != nil {
			c.list[c.minFrequency].Remove(old)
			delete(c.list, c.minFrequency)
			user, ok := old.Value.(*models.User)

			if !ok {
				err = errors.New("failed to convert any to User{}")
			}

			delete(c.frequency, user.Key)
			delete(c.elements, user.Key)
		}
	}

	newList := list.New()
	c.list[1] = newList

	newElem := newList.PushFront(&models.User{Key: key, Value: value})
	c.elements[key] = newElem
	c.frequency[key] = 1

	c.mu.Unlock()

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
