package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Order struct {
	UUID      uuid.UUID `gorm:"primaryKey"`
	Number    string
	CreatedAt time.Time `gorm:"<-:create"`
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt
}

func (o *Order) BeforeCreate(tx *gorm.DB) (err error) {
	o.UUID = uuid.New()
	return
}
