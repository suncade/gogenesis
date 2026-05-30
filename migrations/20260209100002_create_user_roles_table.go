package migrations

import (
	"time"

	"gorm.io/gorm"
)

func init() {
	migrator.AddMigration(&Migration{
		ID:        0,
		Name:      "20260209100002_create_user_roles_table",
		Batch:     0,
		CreatedAt: time.Time{},
		Up:        mig_20260209100002_create_user_roles_table_up,
		Down:      mig_20260209100002_create_user_roles_table_down,
	})
}

func mig_20260209100002_create_user_roles_table_up(tx *gorm.DB) error {
	return tx.Exec(`
		CREATE TABLE IF NOT EXISTS user_roles (
			user_uuid UUID NOT NULL REFERENCES users(uuid) ON DELETE CASCADE,
			role_id BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP,
			deleted_at TIMESTAMP,
			PRIMARY KEY (user_uuid, role_id)
		);
	`).Error
}

func mig_20260209100002_create_user_roles_table_down(tx *gorm.DB) error {
	return tx.Exec(`DROP TABLE IF EXISTS user_roles`).Error
}
