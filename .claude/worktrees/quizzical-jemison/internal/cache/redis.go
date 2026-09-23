package cache

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

// Client wraps a Redis client with application-specific helpers.
type Client struct {
	rdb *redis.Client
}

// New creates a Redis client from the given URL.
// URL format: redis://:password@host:port/db
func New(redisURL string) (*Client, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parsing redis url: %w", err)
	}
	rdb := redis.NewClient(opts)
	return &Client{rdb: rdb}, nil
}

// Ping verifies the Redis connection is alive.
func (c *Client) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
}

// Close shuts down the Redis client.
func (c *Client) Close() error {
	return c.rdb.Close()
}

// --- Blacklist cache ---

const (
	blacklistPrefix = "bl:"
	blacklistTTL    = 5 * time.Minute
)

// SetBlacklisted caches whether a card UID is blacklisted.
func (c *Client) SetBlacklisted(ctx context.Context, cardUID string, blacklisted bool) {
	val := "0"
	if blacklisted {
		val = "1"
	}
	if err := c.rdb.Set(ctx, blacklistPrefix+cardUID, val, blacklistTTL).Err(); err != nil {
		slog.Debug("cache set blacklist failed", "card_uid", cardUID, "error", err.Error())
	}
}

// GetBlacklisted returns (blacklisted, found). found=false means cache miss.
func (c *Client) GetBlacklisted(ctx context.Context, cardUID string) (bool, bool) {
	val, err := c.rdb.Get(ctx, blacklistPrefix+cardUID).Result()
	if err == redis.Nil {
		return false, false
	}
	if err != nil {
		slog.Debug("cache get blacklist failed", "card_uid", cardUID, "error", err.Error())
		return false, false
	}
	return val == "1", true
}

// InvalidateBlacklist removes a card from the blacklist cache.
func (c *Client) InvalidateBlacklist(ctx context.Context, cardUID string) {
	if err := c.rdb.Del(ctx, blacklistPrefix+cardUID).Err(); err != nil {
		slog.Debug("cache invalidate blacklist failed", "card_uid", cardUID, "error", err.Error())
	}
}

// --- Generic helpers ---

// Set stores a key-value pair with TTL.
func (c *Client) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return c.rdb.Set(ctx, key, value, ttl).Err()
}

// Get retrieves a value by key. Returns ("", redis.Nil) on miss.
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.rdb.Get(ctx, key).Result()
}

// Del removes a key.
func (c *Client) Del(ctx context.Context, key string) error {
	return c.rdb.Del(ctx, key).Err()
}
