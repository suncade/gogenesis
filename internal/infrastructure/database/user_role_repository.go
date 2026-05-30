package database

import (
	"context"

	"github.com/google/uuid"
	"github.com/suncade/gogenesis/internal/domain/entity"
	"github.com/suncade/gogenesis/internal/domain/repository"
	"gorm.io/gorm"
)

type userRoleRepository struct {
	db *gorm.DB
}

func NewUserRoleRepository(db *gorm.DB) repository.UserRole {
	if db == nil {
		panic("database is nil")
	}
	return &userRoleRepository{db: db}
}

func (r *userRoleRepository) GetRolesByUserUUID(ctx context.Context, userUUID uuid.UUID) ([]entity.Role, error) {
	var roles []entity.Role
	err := r.db.WithContext(ctx).Table("roles").
		Joins("INNER JOIN user_roles ON user_roles.role_id = roles.id AND user_roles.deleted_at IS NULL").
		Where("user_roles.user_uuid = ? AND roles.deleted_at IS NULL", userUUID).
		Find(&roles).Error
	return roles, err
}

func (r *userRoleRepository) SetRolesForUser(ctx context.Context, userUUID uuid.UUID, roleIDs []int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_uuid = ?", userUUID).Delete(&entity.UserRole{}).Error; err != nil {
			return err
		}
		for _, roleID := range roleIDs {
			if err := tx.Create(&entity.UserRole{UserUUID: userUUID, RoleID: roleID}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
