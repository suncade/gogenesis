package role

import (
	"context"

	"github.com/google/uuid"
	"github.com/suncade/gogenesis/internal/domain/entity"
	"github.com/suncade/gogenesis/internal/domain/repository"
)

type RoleUsecase interface {
	ListRoles(ctx context.Context) ([]RoleResponse, error)
	GetRole(ctx context.Context, id int64) (RoleResponse, error)
	GetMyRoles(ctx context.Context, userUUID string) ([]RoleResponse, error)
	GetUserRoles(ctx context.Context, userUUID string) ([]RoleResponse, error)
	SetUserRoles(ctx context.Context, userUUID string, roleIDs []int64) error
	CreateRole(ctx context.Context, code, name string) (int64, error)
	UpdateRole(ctx context.Context, id int64, code, name string) (RoleResponse, error)
	DeleteRole(ctx context.Context, id int64) error
}

type usecase struct {
	roleRepo     repository.Role
	userRoleRepo repository.UserRole
}

func NewUsecase() *usecase {
	return &usecase{}
}

func (u *usecase) SetRoleRepository(r repository.Role) *usecase {
	u.roleRepo = r
	return u
}

func (u *usecase) SetUserRoleRepository(r repository.UserRole) *usecase {
	u.userRoleRepo = r
	return u
}

func (u *usecase) Validate() RoleUsecase {
	if u.roleRepo == nil || u.userRoleRepo == nil {
		panic("role usecase: missing repository")
	}
	return u
}

func (u *usecase) ListRoles(ctx context.Context) ([]RoleResponse, error) {
	list, err := u.roleRepo.List(ctx)
	if err != nil {
		return nil, err
	}
	return toRoleResponses(list), nil
}

func (u *usecase) GetMyRoles(ctx context.Context, userUUID string) ([]RoleResponse, error) {
	return u.GetUserRoles(ctx, userUUID)
}

func (u *usecase) GetUserRoles(ctx context.Context, userUUID string) ([]RoleResponse, error) {
	parsed, err := uuid.Parse(userUUID)
	if err != nil {
		return nil, err
	}
	roles, err := u.userRoleRepo.GetRolesByUserUUID(ctx, parsed)
	if err != nil {
		return nil, err
	}
	return toRoleResponses(roles), nil
}

func (u *usecase) SetUserRoles(ctx context.Context, userUUID string, roleIDs []int64) error {
	parsed, err := uuid.Parse(userUUID)
	if err != nil {
		return err
	}
	return u.userRoleRepo.SetRolesForUser(ctx, parsed, roleIDs)
}

func (u *usecase) GetRole(ctx context.Context, id int64) (RoleResponse, error) {
	e, err := u.roleRepo.GetByID(ctx, id)
	if err != nil {
		return RoleResponse{}, err
	}
	return toRoleResponse(e), nil
}

func (u *usecase) CreateRole(ctx context.Context, code, name string) (int64, error) {
	e := &entity.Role{Code: code, Name: name}
	if err := u.roleRepo.Create(ctx, e); err != nil {
		return 0, err
	}
	return e.ID, nil
}

func (u *usecase) UpdateRole(ctx context.Context, id int64, code, name string) (RoleResponse, error) {
	e, err := u.roleRepo.GetByID(ctx, id)
	if err != nil {
		return RoleResponse{}, err
	}
	if code != "" {
		e.Code = code
	}
	if name != "" {
		e.Name = name
	}
	if err := u.roleRepo.Update(ctx, &e); err != nil {
		return RoleResponse{}, err
	}
	return toRoleResponse(e), nil
}

func (u *usecase) DeleteRole(ctx context.Context, id int64) error {
	return u.roleRepo.Delete(ctx, id)
}
