package user

import (
	context "context"
	"fmt"

	"github.com/suncade/gogenesis/api/proto/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *handler) Delete(ctx context.Context, req *user.DeleteUserRequest) (resp *user.UpdateDeleteResponse, err error) {
	uuid := req.GetUuid()
	if err = h.validator.Var(uuid, "required,uuid"); err != nil {
		err = status.Errorf(codes.InvalidArgument, fmt.Sprintf("invalid request: %v", err))
		return
	}

	err = h.userUsecase.Delete(ctx, uuid)
	if err != nil {
		err = status.Errorf(codes.Internal, fmt.Sprintf("failed to delete user: %v", err))
		return
	}

	resp = &user.UpdateDeleteResponse{
		Message: "Request Successfully Processed",
	}

	return
}
