package repository

import (
	"context"

	"github.com/suncade/gogenesis/internal/domain/entity"
)

type Role interface {
	GetByID(ctx context.Context, id int64) (entity.Role, error)
	GetByCode(ctx context.Context, code string) (entity.Role, error)
	List(ctx context.Context) ([]entity.Role, error)
	Create(ctx context.Context, e *entity.Role) error
	Update(ctx context.Context, e *entity.Role) error
	Delete(ctx context.Context, id int64) error
}
