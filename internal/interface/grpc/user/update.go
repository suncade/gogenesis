package user

import (
	context "context"
	"errors"
	"fmt"
	"net/http"

	"github.com/suncade/gogenesis/api/proto/user"
	userApplication "github.com/suncade/gogenesis/internal/application/user"
	pkgErrors "github.com/suncade/gogenesis/internal/pkg/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *handler) Update(ctx context.Context, req *user.UpdateUserRequest) (resp *user.UpdateDeleteResponse, err error) {
	in := userApplication.CreateUpdateUserRequest{
		Name:               req.GetName(),
		Username:           req.GetUsername(),
		Email:              req.GetEmail(),
		RoleIDs:            req.GetRoleIds(),
		OldPassword:        req.GetOldPassword(),
		NewPassword:        req.GetNewPassword(),
		NewPasswordConfirm: req.GetNewPasswordConfirm(),
	}
	if err = h.validator.Struct(in); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid request: %v", err)
	}

	err = h.userUsecase.Update(ctx, req.GetUuid(), in)
	if err != nil {
		if errors.Is(err, userApplication.ErrPermissionDenied) {
			return nil, status.Error(codes.PermissionDenied, "can only update yourself")
		}
		var appErr *pkgErrors.ApplicationError
		if errors.As(err, &appErr) {
			if appErr.Status == http.StatusNotFound {
				return nil, status.Error(codes.NotFound, appErr.Error())
			}
			if appErr.Status == http.StatusBadRequest {
				return nil, status.Error(codes.InvalidArgument, appErr.Error())
			}
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to update user: %v", err))
	}

	resp = &user.UpdateDeleteResponse{
		Message: "Request Successfully Processed",
	}

	return
}
