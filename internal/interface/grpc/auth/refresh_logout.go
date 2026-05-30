package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/suncade/gogenesis/api/proto/auth"
	authApplication "github.com/suncade/gogenesis/internal/application/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (h *handler) RefreshToken(ctx context.Context, req *auth.RefreshTokenRequest) (*auth.LoginResponse, error) {
	out, err := h.authUsecase.RefreshToken(ctx, req.GetRefreshToken(), req.GetAccessToken())
	if err != nil {
		if errors.Is(err, authApplication.ErrInvalidToken) {
			return nil, status.Error(codes.Unauthenticated, "invalid or expired refresh token")
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("refresh failed: %v", err))
	}
	return &auth.LoginResponse{
		AccessToken:  out.AccessToken,
		RefreshToken: out.RefreshToken,
		ExpiresIn:    out.ExpiresIn,
		TokenType:    "Bearer",
	}, nil
}

func (h *handler) Logout(ctx context.Context, req *auth.LogoutRequest) (*emptypb.Empty, error) {
	_ = h.authUsecase.Logout(ctx, req.GetAccessToken(), req.GetRefreshToken())
	return &emptypb.Empty{}, nil
}
