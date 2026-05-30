package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRole struct {
	UserUUID  uuid.UUID      `gorm:"primaryKey;type:uuid;column:user_uuid"`
	RoleID    int64          `gorm:"primaryKey;column:role_id"`
	CreatedAt time.Time      `gorm:"<-:create"`
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt
}

func (UserRole) TableName() string { return "user_roles" }
