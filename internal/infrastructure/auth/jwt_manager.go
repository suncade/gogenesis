package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/suncade/gogenesis/internal/config"
	"github.com/suncade/gogenesis/internal/domain/port"
)

type jwtManager struct {
	accessSecret  []byte
	refreshSecret []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
	issuer        string
}

type accessClaims struct {
	jwt.RegisteredClaims
	Roles []string `json:"roles"`
}

// NewJWTManager returns a TokenManager that uses HS256 and config TTLs.
func NewJWTManager(cfg config.Config) port.TokenManager {
	return &jwtManager{
		accessSecret:  []byte(cfg.JWTAccessSecret),
		refreshSecret: []byte(cfg.JWTRefreshSecret),
		accessTTL:     cfg.JWTAccessTTL,
		refreshTTL:    cfg.JWTRefreshTTL,
		issuer:        cfg.AppName,
	}
}

func (m *jwtManager) GenerateAccessToken(userID string, roles []string) (token, jti string, err error) {
	if len(roles) == 0 {
		roles = []string{}
	}
	jti = uuid.New().String()
	now := time.Now()
	claims := accessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			ID:        jti,
			Issuer:    m.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL)),
		},
		Roles: roles,
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString(m.accessSecret)
	if err != nil {
		return "", "", err
	}
	return signed, jti, nil
}

func (m *jwtManager) GenerateRefreshToken(userID string, roles []string) (token, jti string, err error) {
	if len(roles) == 0 {
		roles = []string{}
	}
	jti = uuid.New().String()
	now := time.Now()
	claims := accessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			ID:        jti,
			Issuer:    m.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.refreshTTL)),
		},
		Roles: roles,
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString(m.refreshSecret)
	if err != nil {
		return "", "", err
	}
	return signed, jti, nil
}

func (m *jwtManager) ParseAccessToken(tokenStr string) (userID string, roles []string, jti string, err error) {
	t, err := jwt.ParseWithClaims(tokenStr, &accessClaims{}, func(t *jwt.Token) (interface{}, error) {
		return m.accessSecret, nil
	})
	if err != nil {
		return "", nil, "", err
	}
	claims, ok := t.Claims.(*accessClaims)
	if !ok || !t.Valid {
		return "", nil, "", errors.New("invalid access token")
	}
	return claims.Subject, claims.Roles, claims.ID, nil
}

func (m *jwtManager) ParseRefreshToken(tokenStr string) (userID string, roles []string, jti string, err error) {
	t, err := jwt.ParseWithClaims(tokenStr, &accessClaims{}, func(t *jwt.Token) (interface{}, error) {
		return m.refreshSecret, nil
	})
	if err != nil {
		return "", nil, "", err
	}
	claims, ok := t.Claims.(*accessClaims)
	if !ok || !t.Valid {
		return "", nil, "", errors.New("invalid refresh token")
	}
	return claims.Subject, claims.Roles, claims.ID, nil
}
