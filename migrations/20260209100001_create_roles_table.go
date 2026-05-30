package migrations

import (
	"time"

	"gorm.io/gorm"
)

func init() {
	migrator.AddMigration(&Migration{
		ID:        0,
		Name:      "20260209100001_create_roles_table",
		Batch:     0,
		CreatedAt: time.Time{},
		Up:        mig_20260209100001_create_roles_table_up,
		Down:      mig_20260209100001_create_roles_table_down,
	})
}

func mig_20260209100001_create_roles_table_up(tx *gorm.DB) error {
	return tx.Exec(`
		CREATE TABLE IF NOT EXISTS roles (
			id BIGSERIAL PRIMARY KEY,
			code VARCHAR(50) NOT NULL UNIQUE,
			name VARCHAR(100) NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP,
			deleted_at TIMESTAMP
		);
	`).Error
}

func mig_20260209100001_create_roles_table_down(tx *gorm.DB) error {
	return tx.Exec(`DROP TABLE IF EXISTS roles`).Error
}
