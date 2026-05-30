package entity

import (
	"time"

	"gorm.io/gorm"
)

type Role struct {
	ID        int64          `gorm:"primaryKey"`
	Code      string         `gorm:"uniqueIndex;size:50;not null"`
	Name      string         `gorm:"size:100;not null"`
	CreatedAt time.Time      `gorm:"<-:create"`
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt
}

func (Role) TableName() string { return "roles" }
