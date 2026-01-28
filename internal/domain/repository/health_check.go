package repository

import (
	"context"
)

type HealthCheck interface {
	PingDB(ctx context.Context) (err error)
}
