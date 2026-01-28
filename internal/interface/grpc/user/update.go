package user

import (
	context "context"
	"fmt"

	"github.com/suncade/gogenesis/api/proto/user"
	userApplication "github.com/suncade/gogenesis/internal/application/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *handler) Update(ctx context.Context, req *user.UpdateUserRequest) (resp *user.UpdateDeleteResponse, err error) {
	in := userApplication.CreateUpdateUserRequest{
		Name:     req.GetName(),
		Username: req.GetUsername(),
		Email:    req.GetEmail(),
	}
	if err = h.validator.Struct(in); err != nil {
		err = status.Errorf(codes.InvalidArgument, fmt.Sprintf("invalid request: %v", err))
		return
	}

	err = h.userUsecase.Update(ctx, req.GetUuid(), in)
	if err != nil {
		err = status.Errorf(codes.Internal, fmt.Sprintf("failed to update user: %v", err))
		return
	}

	resp = &user.UpdateDeleteResponse{
		Message: "Request Successfully Processed",
	}

	return
}
