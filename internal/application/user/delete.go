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
	"gorm.io/gorm"
)

func (u *usecase) Delete(ctx context.Context, reqUUID string) (err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	// Normal user can only delete themselves.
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

	err = u.userRepository.Delete(ctx, &user)
	if err != nil {
		err = pkgErrors.New(http.StatusUnprocessableEntity, constants.CODE_DELETE_ERROR, err)
		return
	}

	return
}
