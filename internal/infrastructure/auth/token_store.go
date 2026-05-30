package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/suncade/gogenesis/internal/domain/port"
)

const (
	keyBlacklistPrefix = "auth:blacklist:"
	keyRefreshPrefix   = "auth:refresh:"
)

type tokenStore struct {
	client *redis.Client
}

// NewTokenStore returns a Redis-backed TokenStore.
func NewTokenStore(client *redis.Client) port.TokenStore {
	if client == nil {
		panic("redis client is nil")
	}
	return &tokenStore{client: client}
}

func (s *tokenStore) BlacklistToken(ctx context.Context, jti string, expSec int64) error {
	key := keyBlacklistPrefix + jti
	ttl := time.Duration(expSec) * time.Second
	if ttl <= 0 {
		ttl = time.Hour
	}
	return s.client.Set(ctx, key, "1", ttl).Err()
}

func (s *tokenStore) IsBlacklisted(ctx context.Context, jti string) (bool, error) {
	n, err := s.client.Exists(ctx, keyBlacklistPrefix+jti).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (s *tokenStore) SaveRefreshToken(ctx context.Context, jti, userID string, expSec int64) error {
	key := keyRefreshPrefix + jti
	ttl := time.Duration(expSec) * time.Second
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	return s.client.Set(ctx, key, userID, ttl).Err()
}

func (s *tokenStore) DeleteRefreshToken(ctx context.Context, jti string) error {
	return s.client.Del(ctx, keyRefreshPrefix+jti).Err()
}

func (s *tokenStore) GetRefreshTokenUserID(ctx context.Context, jti string) (string, error) {
	key := keyRefreshPrefix + jti
	val, err := s.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", fmt.Errorf("refresh token not found")
	}
	if err != nil {
		return "", err
	}
	return val, nil
}
