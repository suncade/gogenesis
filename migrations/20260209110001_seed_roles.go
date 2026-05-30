package migrations

import (
	"time"

	"gorm.io/gorm"
)

func init() {
	migrator.AddMigration(&Migration{
		ID:        0,
		Name:      "20260209110001_seed_roles",
		Batch:     0,
		CreatedAt: time.Time{},
		Up:        mig_20260209110001_seed_roles_up,
		Down:      mig_20260209110001_seed_roles_down,
	})
}

func mig_20260209110001_seed_roles_up(tx *gorm.DB) error {
	// if roles table has data, skip (idempotent)
	var count int64
	if err := tx.Raw("SELECT COUNT(*) FROM roles").Scan(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return tx.Exec(`
		INSERT INTO roles (code, name, created_at, updated_at) VALUES
		('admin', 'Administrator', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
		('normal', 'Normal User', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
		('audit', 'Audit User', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`).Error
}

func mig_20260209110001_seed_roles_down(tx *gorm.DB) error {
	return tx.Exec(`DELETE FROM roles WHERE code IN ('admin', 'normal', 'audit')`).Error
}
