package migrations

import (
	"time"

	"gorm.io/gorm"
)

func init() {
	migrator.AddMigration(&Migration{
		ID:        0,
		Name:      "20260209100000_add_password_hash_to_users",
		Batch:     0,
		CreatedAt: time.Time{},
		Up:        mig_20260209100000_add_password_hash_to_users_up,
		Down:      mig_20260209100000_add_password_hash_to_users_down,
	})
}

func mig_20260209100000_add_password_hash_to_users_up(tx *gorm.DB) error {
	return tx.Exec(`ALTER TABLE users ADD COLUMN IF NOT EXISTS password_hash VARCHAR(255) NOT NULL DEFAULT ''`).Error
}

func mig_20260209100000_add_password_hash_to_users_down(tx *gorm.DB) error {
	return tx.Exec(`ALTER TABLE users DROP COLUMN IF EXISTS password_hash`).Error
}
