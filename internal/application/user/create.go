package user

import (
	"context"
	"errors"
	"net/http"

	"github.com/insaneadinesia/gobang/gotel"
	"github.com/insaneadinesia/gobang/logger"
	"github.com/suncade/gogenesis/internal/domain/entity"
	"github.com/suncade/gogenesis/internal/pkg/constants"
	pkgErrors "github.com/suncade/gogenesis/internal/pkg/errors"
	"github.com/suncade/gogenesis/internal/pkg/helper"
	"github.com/suncade/gogenesis/internal/pkg/worker"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func (u *usecase) Create(ctx context.Context, req CreateUpdateUserRequest) (resp CreateUserResponse, err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	if req.Password == "" || req.Password != req.PasswordConfirm {
		err = pkgErrors.New(http.StatusBadRequest, constants.CODE_INVALID_REQUEST, errors.New("password and password_confirm must match"))
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		err = pkgErrors.New(http.StatusInternalServerError, constants.CODE_CREATE_ERROR, err)
		return
	}

	user := entity.User{
		Name:         req.Name,
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hash),
	}

	existingUser, err := u.userRepository.GetByUsernameOrEmail(ctx, req.Username, req.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return
	}

	if existingUser.Username != "" {
		err = pkgErrors.New(http.StatusUnprocessableEntity, constants.CODE_DUPLICATE_USERNAME_OR_EMAIL, errors.New("duplicate username or email"))
		return
	}

	if err = u.userRepository.Create(ctx, &user); err != nil {
		err = pkgErrors.New(http.StatusUnprocessableEntity, constants.CODE_CREATE_ERROR, err)
		return
	}
	if len(req.RoleIDs) > 0 {
		if err = u.userRoleRepo.SetRolesForUser(ctx, user.UUID, req.RoleIDs); err != nil {
			err = pkgErrors.New(http.StatusUnprocessableEntity, constants.CODE_UPDATE_ERROR, err)
			return
		}
	}

	resp = CreateUserResponse{UUID: user.UUID.String()}

	// Inform 3rd Party
	payload := CreatedUserPayload{
		UUID: user.UUID.String(),
	}

	if err = worker.AsynqEnqueueTaskWithTrace(ctx, u.asynqClient, constants.QUEUE_USER_CREATED, payload, 3); err != nil {
		// Log warning but don't fail the request - async task failure shouldn't block user creation
		logger.Log.Warn(ctx, "Failed to enqueue user created task", err.Error())
	}

	return
}
