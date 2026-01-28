package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/suncade/gogenesis/internal/domain/entity"
)

type Order interface {
	GetByUUID(ctx context.Context, uuid uuid.UUID) (entity entity.Order, err error)
	GetAll(ctx context.Context, filter OrderFilter) (entities []entity.Order, err error)
	CountTotal(ctx context.Context, filter OrderFilter) (total int64, err error)
	Create(ctx context.Context, entity *entity.Order) (err error)
	Update(ctx context.Context, entity *entity.Order) (err error)
	Delete(ctx context.Context, entity *entity.Order) (err error)
}

type OrderFilter struct {
	Number string
	Limit  int
	Offset int
}
