package user

import (
	context "context"
	"fmt"

	"github.com/suncade/gogenesis/api/proto/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *handler) GetDetail(ctx context.Context, req *user.GetUserDetailRequest) (resp *user.GetUserDetailResponse, err error) {
	uuid := req.GetUuid()
	if err = h.validator.Var(uuid, "required,uuid"); err != nil {
		err = status.Errorf(codes.InvalidArgument, fmt.Sprintf("invalid request: %v", err))
		return
	}

	out, err := h.userUsecase.GetDetail(ctx, uuid)
	if err != nil {
		err = status.Errorf(codes.Internal, fmt.Sprintf("failed to get user detail: %v", err))
		return
	}

	resp = &user.GetUserDetailResponse{
		Message: "Request Successfully Processed",
		Data: &user.UserData{
			Uuid:      out.UUID,
			Name:      out.Name,
			Username:  out.Username,
			Email:     out.Email,
			CreatedAt: out.CreatedAt,
			UpdatedAt: out.UpdatedAt,
		},
	}

	return
}
