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

func (h *handler) Delete(ctx context.Context, req *user.DeleteUserRequest) (resp *user.UpdateDeleteResponse, err error) {
	uuid := req.GetUuid()
	if err = h.validator.Var(uuid, "required,uuid"); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid request: %v", err)
	}

	err = h.userUsecase.Delete(ctx, uuid)
	if err != nil {
		if errors.Is(err, userApplication.ErrPermissionDenied) {
			return nil, status.Error(codes.PermissionDenied, "can only delete yourself")
		}
		var appErr *pkgErrors.ApplicationError
		if errors.As(err, &appErr) {
			if appErr.Status == http.StatusNotFound {
				return nil, status.Error(codes.NotFound, appErr.Error())
			}
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to delete user: %v", err))
	}

	resp = &user.UpdateDeleteResponse{
		Message: "Request Successfully Processed",
	}

	return
}
