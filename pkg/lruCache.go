package pkg

import (
	"context"
	"homework_4/internal/models"
	"sync"
)

type LRUCache struct {
	Capacity int
	Elements []models.User
	mu       sync.Mutex
}

func (c *LRUCache) Get(ctx context.Context, key string) (any, error) {
	//TODO implement me
	panic("")
}

func (c *LRUCache) Set(ctx context.Context, key string, value any) error {
	//TODO implement me
	panic("")
}

func NewLFUCache() *LRUCache {
	return &LRUCache{}
}
