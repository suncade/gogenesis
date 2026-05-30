package cache

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/suncade/gogenesis/internal/config"
)

// NewRedisClient creates a Redis client for auth (blacklist, refresh tokens).
// Uses RedisAuthDB to isolate from other uses (e.g. Asynq).
func NewRedisClient(cfg config.Config) *redis.Client {
	addr := fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort)
	return redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisAuthDB,
	})
}

// Ping checks Redis connectivity.
func Ping(ctx context.Context, client *redis.Client) error {
	return client.Ping(ctx).Err()
}
