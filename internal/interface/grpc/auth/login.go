package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/suncade/gogenesis/api/proto/auth"
	authApplication "github.com/suncade/gogenesis/internal/application/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *handler) Login(ctx context.Context, req *auth.LoginRequest) (*auth.LoginResponse, error) {
	in := authApplication.LoginRequest{
		Username: req.GetUsername(),
		Email:    req.GetEmail(),
		Password: req.GetPassword(),
	}
	out, err := h.authUsecase.Login(ctx, in)
	if err != nil {
		if errors.Is(err, authApplication.ErrInvalidLoginInput) {
			return nil, status.Error(codes.InvalidArgument, "provide exactly one of username or email")
		}
		if errors.Is(err, authApplication.ErrInvalidCredentials) {
			return nil, status.Error(codes.Unauthenticated, "invalid credentials")
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("login failed: %v", err))
	}
	return &auth.LoginResponse{
		AccessToken:  out.AccessToken,
		RefreshToken: out.RefreshToken,
		ExpiresIn:    out.ExpiresIn,
		TokenType:    "Bearer",
	}, nil
}
