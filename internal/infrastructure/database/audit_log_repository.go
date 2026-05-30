package database

import (
	"context"

	"github.com/suncade/gogenesis/internal/domain/entity"
	"github.com/suncade/gogenesis/internal/domain/repository"
	"gorm.io/gorm"
)

type auditLogRepository struct {
	db *gorm.DB
}

func NewAuditLogRepository(db *gorm.DB) repository.AuditLog {
	if db == nil {
		panic("database is nil")
	}
	return &auditLogRepository{db: db}
}

func (r *auditLogRepository) Create(ctx context.Context, e *entity.AuditLog) error {
	return r.db.WithContext(ctx).Create(e).Error
}

// auditLogSelect used to join users table, to avoid repeating column names
const auditLogSelect = "audit_logs.id, audit_logs.operator_uuid, COALESCE(users.username, users.name, '') as operator_name, audit_logs.operator_source, audit_logs.action, audit_logs.resource_type, audit_logs.resource_id, audit_logs.http_method, audit_logs.request_path, audit_logs.request_body_snapshot, audit_logs.response_status, audit_logs.response_code, audit_logs.error_message, audit_logs.ip_address, audit_logs.user_agent, audit_logs.duration_ms, audit_logs.created_at"

func (r *auditLogRepository) List(ctx context.Context, filter repository.AuditLogFilter, page, pageSize int) ([]entity.AuditLog, int64, error) {
	q := r.db.WithContext(ctx).Table("audit_logs").
		Select(auditLogSelect).
		Joins("LEFT JOIN users ON users.uuid::text = audit_logs.operator_uuid")
	if filter.OperatorUUID != "" {
		q = q.Where("audit_logs.operator_uuid = ?", filter.OperatorUUID)
	}
	if filter.OperatorUsername != "" {
		like := "%" + filter.OperatorUsername + "%"
		q = q.Where("(users.username ILIKE ? OR users.name ILIKE ?)", like, like)
	}
	if filter.Action != "" {
		q = q.Where("audit_logs.action = ?", filter.Action)
	}
	if !filter.TimeFrom.IsZero() {
		q = q.Where("audit_logs.created_at >= ?", filter.TimeFrom)
	}
	if !filter.TimeTo.IsZero() {
		q = q.Where("audit_logs.created_at <= ?", filter.TimeTo)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var list []entity.AuditLog
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	err := q.Order("audit_logs.created_at DESC").Offset(offset).Limit(pageSize).Scan(&list).Error
	return list, total, err
}

func (r *auditLogRepository) ListForExport(ctx context.Context, filter repository.AuditLogFilter, limit int) ([]entity.AuditLog, error) {
	q := r.db.WithContext(ctx).Table("audit_logs").
		Select(auditLogSelect).
		Joins("LEFT JOIN users ON users.uuid::text = audit_logs.operator_uuid")
	if filter.OperatorUUID != "" {
		q = q.Where("audit_logs.operator_uuid = ?", filter.OperatorUUID)
	}
	if filter.OperatorUsername != "" {
		like := "%" + filter.OperatorUsername + "%"
		q = q.Where("(users.username ILIKE ? OR users.name ILIKE ?)", like, like)
	}
	if filter.Action != "" {
		q = q.Where("audit_logs.action = ?", filter.Action)
	}
	if !filter.TimeFrom.IsZero() {
		q = q.Where("audit_logs.created_at >= ?", filter.TimeFrom)
	}
	if !filter.TimeTo.IsZero() {
		q = q.Where("audit_logs.created_at <= ?", filter.TimeTo)
	}
	var list []entity.AuditLog
	err := q.Order("audit_logs.created_at DESC").Limit(limit).Scan(&list).Error
	return list, err
}
