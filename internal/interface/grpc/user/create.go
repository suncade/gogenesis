package user

import (
	context "context"
	"fmt"

	"github.com/suncade/gogenesis/api/proto/user"
	userApplication "github.com/suncade/gogenesis/internal/application/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *handler) Create(ctx context.Context, req *user.CreateUserRequest) (resp *user.CreateUserResponse, err error) {
	in := userApplication.CreateUpdateUserRequest{
		Name:     req.GetName(),
		Username: req.GetUsername(),
		Email:    req.GetEmail(),
	}

	if err = h.validator.Struct(in); err != nil {
		err = status.Errorf(codes.InvalidArgument, fmt.Sprintf("invalid request: %v", err))
		return
	}

	createResp, err := h.userUsecase.Create(ctx, in)
	if err != nil {
		err = status.Errorf(codes.Internal, fmt.Sprintf("failed to create user: %v", err))
		return
	}

	resp = &user.CreateUserResponse{
		Uuid: createResp.UUID,
	}

	return
}
