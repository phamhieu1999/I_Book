package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// AnalyticsCache caches analytics queries
type AnalyticsCache interface {
	GetDashboardStats(ctx context.Context) (*DashboardStats, error)
	SetDashboardStats(ctx context.Context, stats *DashboardStats) error
	GetRevenueStats(ctx context.Context, period string) (*RevenueStats, error)
	SetRevenueStats(ctx context.Context, period string, stats *RevenueStats) error
	GetTopBooks(ctx context.Context, limit int) ([]TopBook, error)
	SetTopBooks(ctx context.Context, limit int, books []TopBook) error
	InvalidateAll(ctx context.Context) error
}

type redisAnalyticsCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewAnalyticsCache(c *redis.Client, ttl time.Duration) AnalyticsCache {
	return &redisAnalyticsCache{
		client: c,
		ttl:    ttl,
	}
}

func (c *redisAnalyticsCache) GetDashboardStats(ctx context.Context) (*DashboardStats, error) {
	key := "analytics:dashboard"
	b, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}
	var stats DashboardStats
	if err := json.Unmarshal(b, &stats); err != nil {
		return nil, err
	}
	return &stats, nil
}

func (c *redisAnalyticsCache) SetDashboardStats(ctx context.Context, stats *DashboardStats) error {
	key := "analytics:dashboard"
	data, err := json.Marshal(stats)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, c.ttl).Err()
}

func (c *redisAnalyticsCache) GetRevenueStats(ctx context.Context, period string) (*RevenueStats, error) {
	key := fmt.Sprintf("analytics:revenue:%s", period)
	b, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}
	var stats RevenueStats
	if err := json.Unmarshal(b, &stats); err != nil {
		return nil, err
	}
	return &stats, nil
}

func (c *redisAnalyticsCache) SetRevenueStats(ctx context.Context, period string, stats *RevenueStats) error {
	key := fmt.Sprintf("analytics:revenue:%s", period)
	data, err := json.Marshal(stats)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, c.ttl).Err()
}

func (c *redisAnalyticsCache) GetTopBooks(ctx context.Context, limit int) ([]TopBook, error) {
	key := fmt.Sprintf("analytics:topbooks:%d", limit)
	b, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}
	var books []TopBook
	if err := json.Unmarshal(b, &books); err != nil {
		return nil, err
	}
	return books, nil
}

func (c *redisAnalyticsCache) SetTopBooks(ctx context.Context, limit int, books []TopBook) error {
	key := fmt.Sprintf("analytics:topbooks:%d", limit)
	data, err := json.Marshal(books)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, c.ttl).Err()
}

func (c *redisAnalyticsCache) InvalidateAll(ctx context.Context) error {
	// Delete all analytics cache keys
	iter := c.client.Scan(ctx, 0, "analytics:*", 0).Iterator()
	for iter.Next(ctx) {
		_ = c.client.Del(ctx, iter.Val())
	}
	return iter.Err()
}

