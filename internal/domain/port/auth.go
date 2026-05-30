package port

import "context"

// TokenManager generates and parses JWT access/refresh tokens.
type TokenManager interface {
	GenerateAccessToken(userID string, roles []string) (token, jti string, err error)
	GenerateRefreshToken(userID string, roles []string) (token, jti string, err error)
	ParseAccessToken(tokenStr string) (userID string, roles []string, jti string, err error)
	ParseRefreshToken(tokenStr string) (userID string, roles []string, jti string, err error)
}

// TokenStore handles token blacklist and refresh token state in Redis.
type TokenStore interface {
	BlacklistToken(ctx context.Context, jti string, expSec int64) error
	IsBlacklisted(ctx context.Context, jti string) (bool, error)
	SaveRefreshToken(ctx context.Context, jti, userID string, expSec int64) error
	DeleteRefreshToken(ctx context.Context, jti string) error
	GetRefreshTokenUserID(ctx context.Context, jti string) (string, error)
}
