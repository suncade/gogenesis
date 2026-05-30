package user

import (
	"context"
	"errors"

	"github.com/hibiken/asynq"
	"github.com/suncade/gogenesis/internal/domain/repository"
)

// ErrPermissionDenied is returned when a normal user tries to modify/delete another user.
var ErrPermissionDenied = errors.New("permission denied: can only modify or delete yourself")

type UserUsecase interface {
	Create(ctx context.Context, req CreateUpdateUserRequest) (resp CreateUserResponse, err error)
	GetAll(ctx context.Context, req GetAllUserRequest) (resp GetAllUserResponse, err error)
	GetDetail(ctx context.Context, reqUUID string) (resp UserDetailResponse, err error)
	Update(ctx context.Context, reqUUID string, req CreateUpdateUserRequest) (err error)
	Delete(ctx context.Context, reqUUID string) (err error)
	ResetPassword(ctx context.Context, userUUID, newPassword, newPasswordConfirm string) (err error)
	Inform3rdParty(ctx context.Context, req CreatedUserPayload) (err error)
}

type usecase struct {
	userRepository   repository.User
	userRoleRepo     repository.UserRole
	asynqClient      *asynq.Client
}

func NewUsecase() *usecase {
	return &usecase{}
}

func (u *usecase) SetUserRepository(repo repository.User) *usecase {
	u.userRepository = repo
	return u
}

func (u *usecase) SetUserRoleRepository(repo repository.UserRole) *usecase {
	u.userRoleRepo = repo
	return u
}

func (u *usecase) SetAsynqClient(client *asynq.Client) *usecase {
	u.asynqClient = client
	return u
}

func (u *usecase) Validate() UserUsecase {
	if u.userRepository == nil {
		panic("userRepository is nil")
	}
	if u.userRoleRepo == nil {
		panic("userRoleRepo is nil")
	}
	if u.asynqClient == nil {
		panic("asynqClient is nil")
	}
	return u
}
