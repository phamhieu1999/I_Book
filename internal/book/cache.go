package book

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache interface {
	GetByID(ctx context.Context, id int64) (*BookWithDetail, error)
	SetByID(ctx context.Context, b *BookWithDetail) error
	DeleteByID(ctx context.Context, id int64) error
}

type redisCache struct {
	client *redis.Client
}

func NewRedisCache(c *redis.Client) Cache {
	return &redisCache{client: c}
}

func (c *redisCache) key(id int64) string {
	return fmt.Sprintf("book:%d", id)
}

func (c *redisCache) GetByID(ctx context.Context, id int64) (*BookWithDetail, error) {
	b, err := c.client.Get(ctx, c.key(id)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}
	var res BookWithDetail
	if err := json.Unmarshal(b, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func (c *redisCache) SetByID(ctx context.Context, b *BookWithDetail) error {
	data, err := json.Marshal(b)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, c.key(b.ID), data, 10*time.Minute).Err()
}

func (c *redisCache) DeleteByID(ctx context.Context, id int64) error {
	return c.client.Del(ctx, c.key(id)).Err()
}


