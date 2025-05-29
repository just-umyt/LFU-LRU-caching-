package pkg

import "context"

type LFUCache struct {
}

func (c *LFUCache) Get(ctx context.Context, key string) (any, error) {
	//TODO implement me
	panic("implement me")
}

func (c *LFUCache) Set(ctx context.Context, key string, value any) error {
	//TODO implement me
	panic("implement me")
}

func NewLRUCache() *LRUCache {
	return &LRUCache{}
}
