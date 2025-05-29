package cache

import (
	"context"
	"homework_4/pkg"
)

type Client struct {
	cache pkg.Cache
}

func (c *Client) Set(ctx context.Context, key string, value any) error {
	//TODO implement me
	if err := c.cache.Set(ctx, key, value); err != nil {
		return err
	}

	return nil
}

func (c *Client) Get(ctx context.Context, key string) (any, error) {
	//TODO implement me
	data, err := c.cache.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	return data, nil
}

func NewClient(cache pkg.Cache) *Client {
	return &Client{
		cache: cache,
	}
}
