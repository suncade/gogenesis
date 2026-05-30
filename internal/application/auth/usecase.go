package auth

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/suncade/gogenesis/internal/config"
	"github.com/suncade/gogenesis/internal/domain/port"
	"github.com/suncade/gogenesis/internal/domain/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase interface {
	Login(ctx context.Context, req LoginRequest) (LoginResponse, error)
	RefreshToken(ctx context.Context, refreshToken, accessTokenToRevoke string) (LoginResponse, error)
	Logout(ctx context.Context, accessToken, refreshToken string) error
}

type usecase struct {
	cfg          config.Config
	userRepo     repository.User
	userRoleRepo repository.UserRole
	tokenManager port.TokenManager
	tokenStore   port.TokenStore
}

func NewUsecase() *usecase {
	return &usecase{}
}

func (u *usecase) SetConfig(cfg config.Config) *usecase {
	u.cfg = cfg
	return u
}

func (u *usecase) SetUserRepository(r repository.User) *usecase {
	u.userRepo = r
	return u
}

func (u *usecase) SetUserRoleRepository(r repository.UserRole) *usecase {
	u.userRoleRepo = r
	return u
}

func (u *usecase) SetTokenManager(m port.TokenManager) *usecase {
	u.tokenManager = m
	return u
}

func (u *usecase) SetTokenStore(s port.TokenStore) *usecase {
	u.tokenStore = s
	return u
}

func (u *usecase) Validate() AuthUsecase {
	if u.userRepo == nil || u.userRoleRepo == nil || u.tokenManager == nil || u.tokenStore == nil {
		panic("auth usecase: missing dependency")
	}
	return u
}

// exactlyOneOfUsernameEmail returns true if exactly one of username, email is non-empty.
func exactlyOneOfUsernameEmail(username, email string) bool {
	u := username != ""
	e := email != ""
	return (u && !e) || (!u && e)
}

func (u *usecase) Login(ctx context.Context, req LoginRequest) (LoginResponse, error) {
	if !exactlyOneOfUsernameEmail(req.Username, req.Email) {
		return LoginResponse{}, ErrInvalidLoginInput
	}
	if req.Password == "" {
		return LoginResponse{}, ErrInvalidLoginInput
	}

	user, err := u.userRepo.GetByUsernameOrEmail(ctx, req.Username, req.Email)
	if err != nil {
		return LoginResponse{}, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return LoginResponse{}, ErrInvalidCredentials
	}

	roles, err := u.roleCodesForUser(ctx, user.UUID)
	if err != nil {
		return LoginResponse{}, err
	}

	userID := user.UUID.String()
	accessToken, _, err := u.tokenManager.GenerateAccessToken(userID, roles)
	if err != nil {
		return LoginResponse{}, err
	}
	refreshToken, jti, err := u.tokenManager.GenerateRefreshToken(userID, roles)
	if err != nil {
		return LoginResponse{}, err
	}

	expSec := int64(u.cfg.JWTRefreshTTL.Seconds())
	if err := u.tokenStore.SaveRefreshToken(ctx, jti, userID, expSec); err != nil {
		return LoginResponse{}, err
	}

	return LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(u.cfg.JWTAccessTTL.Seconds()),
	}, nil
}

func (u *usecase) roleCodesForUser(ctx context.Context, userUUID uuid.UUID) ([]string, error) {
	roles, err := u.userRoleRepo.GetRolesByUserUUID(ctx, userUUID)
	if err != nil {
		return nil, err
	}
	codes := make([]string, len(roles))
	for i := range roles {
		codes[i] = roles[i].Code
	}
	return codes, nil
}

func (u *usecase) RefreshToken(ctx context.Context, refreshToken, accessTokenToRevoke string) (LoginResponse, error) {
	if refreshToken == "" {
		return LoginResponse{}, ErrInvalidToken
	}
	userID, roles, jti, err := u.tokenManager.ParseRefreshToken(refreshToken)
	if err != nil {
		return LoginResponse{}, ErrInvalidToken
	}
	storedUserID, err := u.tokenStore.GetRefreshTokenUserID(ctx, jti)
	if err != nil || storedUserID != userID {
		return LoginResponse{}, ErrInvalidToken
	}

	// Invalidate old refresh token (optional: blacklist; we delete from store so it can't be reused)
	_ = u.tokenStore.DeleteRefreshToken(ctx, jti)

	// if the caller provides the current access token, add it to the blacklist and invalidate the old access token immediately after refresh
	if accessTokenToRevoke != "" {
		_, _, accessJti, err := u.tokenManager.ParseAccessToken(accessTokenToRevoke)
		if err == nil {
			expSec := int64(u.cfg.JWTAccessTTL.Seconds())
			if expSec <= 0 {
				expSec = 3600
			}
			_ = u.tokenStore.BlacklistToken(ctx, accessJti, expSec)
		}
	}

	accessToken, _, err := u.tokenManager.GenerateAccessToken(userID, roles)
	if err != nil {
		return LoginResponse{}, err
	}
	newRefresh, newJti, err := u.tokenManager.GenerateRefreshToken(userID, roles)
	if err != nil {
		return LoginResponse{}, err
	}
	expSec := int64(u.cfg.JWTRefreshTTL.Seconds())
	if err := u.tokenStore.SaveRefreshToken(ctx, newJti, userID, expSec); err != nil {
		return LoginResponse{}, err
	}

	return LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefresh,
		ExpiresIn:    int64(u.cfg.JWTAccessTTL.Seconds()),
	}, nil
}

func (u *usecase) Logout(ctx context.Context, accessToken, refreshToken string) error {
	// Blacklist access token if present
	if accessToken != "" {
		_, _, jti, err := u.tokenManager.ParseAccessToken(accessToken)
		if err == nil {
			// Use remaining TTL; if we don't have exp, use 1 hour
			_ = u.tokenStore.BlacklistToken(ctx, jti, 3600)
		}
	}
	if refreshToken != "" {
		_, _, jti, err := u.tokenManager.ParseRefreshToken(refreshToken)
		if err == nil {
			_ = u.tokenStore.DeleteRefreshToken(ctx, jti)
		}
	}
	return nil
}

// Sentinel errors for auth usecase.
var (
	ErrInvalidLoginInput  = errors.New("invalid login input: provide exactly one of username or email")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid or expired token")
)

// Ensure usecase implements AuthUsecase.
var _ AuthUsecase = (*usecase)(nil)
