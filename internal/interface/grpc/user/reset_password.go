package user

import (
	context "context"
	"errors"
	"fmt"
	"net/http"

	"github.com/suncade/gogenesis/api/proto/user"
	pkgErrors "github.com/suncade/gogenesis/internal/pkg/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *handler) ResetPassword(ctx context.Context, req *user.ResetPasswordRequest) (resp *user.UpdateDeleteResponse, err error) {
	if req.GetUserUuid() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_uuid is required")
	}
	if err = h.userUsecase.ResetPassword(ctx, req.GetUserUuid(), req.GetNewPassword(), req.GetNewPasswordConfirm()); err != nil {
		var appErr *pkgErrors.ApplicationError
		if errors.As(err, &appErr) {
			switch appErr.Status {
			case http.StatusBadRequest:
				return nil, status.Error(codes.InvalidArgument, appErr.Error())
			case http.StatusNotFound:
				return nil, status.Error(codes.NotFound, appErr.Error())
			}
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to reset password: %v", err))
	}

	resp = &user.UpdateDeleteResponse{
		Message: "Request Successfully Processed",
	}
	return
}

