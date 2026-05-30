package migrations

import (
	"time"

	"gorm.io/gorm"
)

func init() {
	migrator.AddMigration(&Migration{
		ID:        0,
		Name:      "20260209110003_create_orders_table",
		Batch:     0,
		CreatedAt: time.Time{},
		Up:        mig_20260209110003_create_orders_table_up,
		Down:      mig_20260209110003_create_orders_table_down,
	})
}

func mig_20260209110003_create_orders_table_up(tx *gorm.DB) error {
	err := tx.Exec(`
        CREATE TABLE IF NOT EXISTS orders (
            uuid UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
            number VARCHAR(255) NOT NULL,
            created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
            updated_at TIMESTAMP,
            deleted_at TIMESTAMP
        );`).Error
	return err
}

func mig_20260209110003_create_orders_table_down(tx *gorm.DB) error {
	return tx.Exec(`DROP TABLE IF EXISTS orders`).Error
}
