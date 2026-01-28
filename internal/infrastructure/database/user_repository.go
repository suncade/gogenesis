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

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repository.User {
	if db == nil {
		panic("database is nil")
	}

	return &userRepository{db}
}

func (u *userRepository) GetByUUID(ctx context.Context, uuid uuid.UUID) (entity entity.User, err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	err = u.db.WithContext(ctx).Last(&entity, uuid).Error
	return
}

func (u *userRepository) GetByUsernameOrEmail(ctx context.Context, username, email string) (entity entity.User, err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	err = u.db.WithContext(ctx).Where("username = ? OR email = ?", username, email).Take(&entity).Error
	return
}

func (u *userRepository) GetAll(ctx context.Context, filter repository.UserFilter) (entities []entity.User, err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	err = u.buildQuery(ctx, filter).Limit(filter.Limit).Offset(filter.Offset).Find(&entities).Error
	return
}

func (u *userRepository) CountTotal(ctx context.Context, filter repository.UserFilter) (total int64, err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	err = u.buildQuery(ctx, filter).Model(&entity.User{}).Count(&total).Error
	return
}

func (u *userRepository) Create(ctx context.Context, entity *entity.User) (err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	err = u.db.WithContext(ctx).Create(entity).Error
	return
}

func (u *userRepository) Update(ctx context.Context, entity *entity.User) (err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	err = u.db.WithContext(ctx).Save(entity).Error
	return
}

func (u *userRepository) Delete(ctx context.Context, entity *entity.User) (err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	err = u.db.WithContext(ctx).Delete(entity).Error
	return
}

func (u *userRepository) buildQuery(ctx context.Context, filter repository.UserFilter) (db *gorm.DB) {
	db = u.db.WithContext(ctx)

	if filter.Name != "" {
		db = db.Where("name ILIKE ?", "%"+filter.Name+"%")
	}

	if filter.Email != "" {
		db = db.Where("email = ?", filter.Email)
	}

	if filter.Username != "" {
		db = db.Where("username = ?", filter.Username)
	}

	return
}
