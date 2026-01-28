package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/suncade/gogenesis/internal/domain/entity"
)

type User interface {
	GetByUUID(ctx context.Context, uuid uuid.UUID) (entity entity.User, err error)
	GetByUsernameOrEmail(ctx context.Context, username, email string) (entity entity.User, err error)
	GetAll(ctx context.Context, filter UserFilter) (entities []entity.User, err error)
	CountTotal(ctx context.Context, filter UserFilter) (total int64, err error)
	Create(ctx context.Context, entity *entity.User) (err error)
	Update(ctx context.Context, entity *entity.User) (err error)
	Delete(ctx context.Context, entity *entity.User) (err error)
}

type UserFilter struct {
	Name     string
	Username string
	Email    string
	Limit    int
	Offset   int
}
