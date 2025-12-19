package book

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// AdvancedCache extends the basic cache with list caching and warming
type AdvancedCache interface {
	Cache
	GetList(ctx context.Context, opts ListOptions) ([]BookWithDetail, error)
	SetList(ctx context.Context, opts ListOptions, books []BookWithDetail) error
	DeleteList(ctx context.Context) error
	WarmCache(ctx context.Context, bookIDs []int64) error
}

type advancedRedisCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewAdvancedRedisCache(c *redis.Client, ttl time.Duration) AdvancedCache {
	return &advancedRedisCache{
		client: c,
		ttl:    ttl,
	}
}

func (c *advancedRedisCache) key(id int64) string {
	return fmt.Sprintf("book:%d", id)
}

func (c *advancedRedisCache) listKey(opts ListOptions) string {
	// Create a hash of the options to use as cache key
	keyData := fmt.Sprintf("%s:%d:%d:%d:%d:%s",
		opts.Query,
		opts.MinPrice,
		opts.MaxPrice,
		opts.Page,
		opts.PageSize,
		opts.Sort,
	)
	hash := md5.Sum([]byte(keyData))
	return fmt.Sprintf("book:list:%s", hex.EncodeToString(hash[:]))
}

func (c *advancedRedisCache) GetByID(ctx context.Context, id int64) (*BookWithDetail, error) {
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

func (c *advancedRedisCache) SetByID(ctx context.Context, b *BookWithDetail) error {
	data, err := json.Marshal(b)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, c.key(b.ID), data, c.ttl).Err()
}

func (c *advancedRedisCache) DeleteByID(ctx context.Context, id int64) error {
	// Also invalidate list caches when a book is deleted/updated
	_ = c.DeleteList(ctx)
	return c.client.Del(ctx, c.key(id)).Err()
}

func (c *advancedRedisCache) GetList(ctx context.Context, opts ListOptions) ([]BookWithDetail, error) {
	key := c.listKey(opts)
	b, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}
	var res []BookWithDetail
	if err := json.Unmarshal(b, &res); err != nil {
		return nil, err
	}
	return res, nil
}

func (c *advancedRedisCache) SetList(ctx context.Context, opts ListOptions, books []BookWithDetail) error {
	key := c.listKey(opts)
	data, err := json.Marshal(books)
	if err != nil {
		return err
	}
	// Shorter TTL for list cache (5 minutes vs 10 minutes for individual books)
	return c.client.Set(ctx, key, data, 5*time.Minute).Err()
}

func (c *advancedRedisCache) DeleteList(ctx context.Context) error {
	// Delete all list cache keys (pattern matching)
	iter := c.client.Scan(ctx, 0, "book:list:*", 0).Iterator()
	for iter.Next(ctx) {
		_ = c.client.Del(ctx, iter.Val())
	}
	return iter.Err()
}

// WarmCache pre-loads popular books into cache
func (c *advancedRedisCache) WarmCache(ctx context.Context, bookIDs []int64) error {
	// This is a placeholder - actual implementation would fetch books from DB
	// and cache them. For now, just return success.
	// In production, this would be called by a background job.
	return nil
}

