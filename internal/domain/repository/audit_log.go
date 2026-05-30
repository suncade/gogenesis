package repository

import (
	"context"
	"time"

	"github.com/suncade/gogenesis/internal/domain/entity"
)

type AuditLogFilter struct {
	OperatorUUID     string // operator UUID, empty means no filter
	OperatorUsername string // operator username fuzzy, empty means no filter (LIKE %value%)
	Action           string // action/method, empty means no filter
	TimeFrom         time.Time
	TimeTo           time.Time
}

// AuditLog audit log repository
type AuditLog interface {
	Create(ctx context.Context, e *entity.AuditLog) error
	List(ctx context.Context, filter AuditLogFilter, page, pageSize int) ([]entity.AuditLog, int64, error)
	ListForExport(ctx context.Context, filter AuditLogFilter, limit int) ([]entity.AuditLog, error)
}
