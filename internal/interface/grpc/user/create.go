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

func (h *handler) Create(ctx context.Context, req *user.CreateUserRequest) (resp *user.CreateUserResponse, err error) {
	in := userApplication.CreateUpdateUserRequest{
		Name:            req.GetName(),
		Username:        req.GetUsername(),
		Email:           req.GetEmail(),
		Password:        req.GetPassword(),
		PasswordConfirm: req.GetPasswordConfirm(),
		RoleIDs:         req.GetRoleIds(),
	}

	if err = h.validator.Struct(in); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid request: %v", err)
	}

	createResp, err := h.userUsecase.Create(ctx, in)
	if err != nil {
		var appErr *pkgErrors.ApplicationError
		if errors.As(err, &appErr) {
			switch appErr.Status {
			case http.StatusBadRequest:
				return nil, status.Error(codes.InvalidArgument, appErr.Error())
			case http.StatusUnprocessableEntity:
				return nil, status.Error(codes.AlreadyExists, appErr.Error())
			}
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to create user: %v", err))
	}

	resp = &user.CreateUserResponse{
		Uuid: createResp.UUID,
	}

	return
}
