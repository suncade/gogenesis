package user

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/insaneadinesia/gobang/gotel"
	"github.com/suncade/gogenesis/internal/pkg/constants"
	pkgErrors "github.com/suncade/gogenesis/internal/pkg/errors"
	"github.com/suncade/gogenesis/internal/pkg/helper"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func (u *usecase) ResetPassword(ctx context.Context, userUUID, newPassword, newPasswordConfirm string) (err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	if newPassword == "" || newPassword != newPasswordConfirm {
		return pkgErrors.New(http.StatusBadRequest, constants.CODE_INVALID_REQUEST, errors.New("new_password and new_password_confirm must match"))
	}
	parsed, err := uuid.Parse(userUUID)
	if err != nil {
		return pkgErrors.New(http.StatusBadRequest, constants.CODE_INVALID_REQUEST, err)
	}
	user, err := u.userRepository.GetByUUID(ctx, parsed)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return pkgErrors.New(http.StatusNotFound, constants.CODE_RECORD_NOT_FOUND, err)
		}
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return pkgErrors.New(http.StatusInternalServerError, constants.CODE_UPDATE_ERROR, err)
	}
	user.PasswordHash = string(hash)
	return u.userRepository.Update(ctx, &user)
}
