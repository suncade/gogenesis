package migrations

import (
	"time"

	"gorm.io/gorm"
)

func init() {
	migrator.AddMigration(&Migration{
		ID:        0,
		Name:      "20260209110000_create_audit_logs_table",
		Batch:     0,
		CreatedAt: time.Time{},
		Up:        mig_20260209110000_create_audit_logs_table_up,
		Down:      mig_20260209110000_create_audit_logs_table_down,
	})
}

func mig_20260209110000_create_audit_logs_table_up(tx *gorm.DB) error {
	return tx.Exec(`
		CREATE TABLE IF NOT EXISTS audit_logs (
			id BIGSERIAL PRIMARY KEY,
			operator_uuid VARCHAR(36),
			operator_name VARCHAR(100),
			operator_source VARCHAR(32),
			action VARCHAR(256) NOT NULL,
			resource_type VARCHAR(64),
			resource_id VARCHAR(64),
			http_method VARCHAR(16),
			request_path VARCHAR(512),
			request_body_snapshot TEXT,
			response_status VARCHAR(32),
			response_code INT,
			error_message TEXT,
			ip_address VARCHAR(64),
			user_agent VARCHAR(512),
			duration_ms BIGINT,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_audit_logs_operator_created ON audit_logs(operator_uuid, created_at);
		CREATE INDEX IF NOT EXISTS idx_audit_logs_action_created ON audit_logs(action, created_at);
		CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at);
		CREATE INDEX IF NOT EXISTS idx_audit_logs_resource_type ON audit_logs(resource_type);
	`).Error
}

func mig_20260209110000_create_audit_logs_table_down(tx *gorm.DB) error {
	return tx.Exec(`DROP TABLE IF EXISTS audit_logs`).Error
}
