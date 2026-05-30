package database

import (
	"context"

	"github.com/suncade/gogenesis/internal/domain/entity"
	"github.com/suncade/gogenesis/internal/domain/repository"
	"gorm.io/gorm"
)

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) repository.Role {
	if db == nil {
		panic("database is nil")
	}
	return &roleRepository{db: db}
}

func (r *roleRepository) GetByID(ctx context.Context, id int64) (entity.Role, error) {
	var e entity.Role
	err := r.db.WithContext(ctx).First(&e, id).Error
	return e, err
}

func (r *roleRepository) GetByCode(ctx context.Context, code string) (entity.Role, error) {
	var e entity.Role
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&e).Error
	return e, err
}

func (r *roleRepository) List(ctx context.Context) ([]entity.Role, error) {
	var list []entity.Role
	err := r.db.WithContext(ctx).Find(&list).Error
	return list, err
}

func (r *roleRepository) Create(ctx context.Context, e *entity.Role) error {
	return r.db.WithContext(ctx).Create(e).Error
}

func (r *roleRepository) Update(ctx context.Context, e *entity.Role) error {
	return r.db.WithContext(ctx).Save(e).Error
}

func (r *roleRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&entity.Role{}, id).Error
}
