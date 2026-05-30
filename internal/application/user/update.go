package user

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/insaneadinesia/gobang/gotel"
	"github.com/suncade/gogenesis/internal/pkg/authctx"
	"github.com/suncade/gogenesis/internal/pkg/constants"
	pkgErrors "github.com/suncade/gogenesis/internal/pkg/errors"
	"github.com/suncade/gogenesis/internal/pkg/helper"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func (u *usecase) Update(ctx context.Context, reqUUID string, req CreateUpdateUserRequest) (err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	// Normal user can only update themselves.
	currentID, ok := authctx.UserID(ctx)
	if !ok {
		return ErrPermissionDenied
	}
	if !authctx.HasRole(ctx, "admin") && reqUUID != currentID {
		return ErrPermissionDenied
	}

	parseUUID, err := uuid.Parse(reqUUID)
	if err != nil {
		return
	}

	user, err := u.userRepository.GetByUUID(ctx, parseUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = pkgErrors.New(http.StatusNotFound, constants.CODE_RECORD_NOT_FOUND, err)
		}
		return
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Username != "" {
		user.Username = req.Username
	}

	// Optional: replace user roles (when RoleIDs is set)
	if req.RoleIDs != nil {
		if err = u.userRoleRepo.SetRolesForUser(ctx, user.UUID, req.RoleIDs); err != nil {
			return pkgErrors.New(http.StatusUnprocessableEntity, constants.CODE_UPDATE_ERROR, err)
		}
	}

	// Optional: change password (old + new + confirm)
	if req.OldPassword != "" && req.NewPassword != "" && req.NewPasswordConfirm != "" {
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
			return pkgErrors.New(http.StatusBadRequest, constants.CODE_INVALID_REQUEST, errors.New("old password mismatch"))
		}
		if req.NewPassword != req.NewPasswordConfirm {
			return pkgErrors.New(http.StatusBadRequest, constants.CODE_INVALID_REQUEST, errors.New("new_password and new_password_confirm must match"))
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			return pkgErrors.New(http.StatusInternalServerError, constants.CODE_UPDATE_ERROR, err)
		}
		user.PasswordHash = string(hash)
	}

	if err = u.userRepository.Update(ctx, &user); err != nil {
		return pkgErrors.New(http.StatusUnprocessableEntity, constants.CODE_UPDATE_ERROR, err)
	}
	return nil
}
