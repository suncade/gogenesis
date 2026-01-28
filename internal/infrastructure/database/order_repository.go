package database

import (
	"context"

	"github.com/google/uuid"
	"github.com/insaneadinesia/gobang/gotel"
	"github.com/suncade/gogenesis/internal/domain/entity"
	"github.com/suncade/gogenesis/internal/domain/repository"
	"github.com/suncade/gogenesis/internal/pkg/helper"
	"gorm.io/gorm"
)

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) repository.Order {
	if db == nil {
		panic("database is nil")
	}

	return &orderRepository{db}
}

func (o *orderRepository) GetByUUID(ctx context.Context, uuid uuid.UUID) (entity entity.Order, err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	err = o.db.WithContext(ctx).Last(&entity, uuid).Error
	return
}

func (o *orderRepository) GetAll(ctx context.Context, filter repository.OrderFilter) (entities []entity.Order, err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	err = o.buildQuery(ctx, filter).Limit(filter.Limit).Offset(filter.Offset).Find(&entities).Error
	return
}

func (o *orderRepository) CountTotal(ctx context.Context, filter repository.OrderFilter) (total int64, err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	err = o.buildQuery(ctx, filter).Model(&entity.Order{}).Count(&total).Error
	return
}

func (o *orderRepository) Create(ctx context.Context, entity *entity.Order) (err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	err = o.db.WithContext(ctx).Create(entity).Error
	return
}

func (o *orderRepository) Update(ctx context.Context, entity *entity.Order) (err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	err = o.db.WithContext(ctx).Save(entity).Error
	return
}

func (o *orderRepository) Delete(ctx context.Context, entity *entity.Order) (err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	err = o.db.WithContext(ctx).Delete(entity).Error
	return
}

func (o *orderRepository) buildQuery(ctx context.Context, filter repository.OrderFilter) (db *gorm.DB) {
	db = o.db.WithContext(ctx)

	if filter.Number != "" {
		db = db.Where("number ILIKE ?", "%"+filter.Number+"%")
	}

	return
}
