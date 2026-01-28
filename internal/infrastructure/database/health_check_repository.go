package database

import (
	"context"

	"github.com/insaneadinesia/gobang/gotel"
	"github.com/suncade/gogenesis/internal/domain/repository"
	"github.com/suncade/gogenesis/internal/pkg/helper"
	"gorm.io/gorm"
)

type healthCheckRepository struct {
	db *gorm.DB
}

func NewHealthCheckRepository(db *gorm.DB) repository.HealthCheck {
	if db == nil {
		panic("database is nil")
	}

	return &healthCheckRepository{
		db: db,
	}
}

func (r *healthCheckRepository) PingDB(ctx context.Context) (err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	db, _ := r.db.DB()
	err = db.PingContext(ctx)
	return
}
