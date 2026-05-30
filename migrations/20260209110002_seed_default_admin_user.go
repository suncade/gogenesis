package migrations

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// default admin initial password (only used for initial deployment, please modify after first login)
const defaultAdminPassword = "Admin@123"

func init() {
	migrator.AddMigration(&Migration{
		ID:        0,
		Name:      "20260209110002_seed_default_admin_user",
		Batch:     0,
		CreatedAt: time.Time{},
		Up:        mig_20260209110002_seed_default_admin_user_up,
		Down:      mig_20260209110002_seed_default_admin_user_down,
	})
}

func mig_20260209110002_seed_default_admin_user_up(tx *gorm.DB) error {
	var count int64
	if err := tx.Raw("SELECT COUNT(*) FROM users WHERE username = ? OR email = ?", "admin", "admin@test.com").Scan(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(defaultAdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	adminUUID := uuid.New()
	if err := tx.Exec(`
		INSERT INTO users (uuid, name, username, email, password_hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
	`, adminUUID, "admin", "admin", "admin@test.com", string(hash)).Error; err != nil {
		return err
	}

	var roleID int64
	if err := tx.Raw("SELECT id FROM roles WHERE code = ?", "admin").Scan(&roleID).Error; err != nil {
		return err
	}
	if roleID == 0 {
		return errors.New("migration seed_default_admin_user requires admin role to exist; run seed_roles first")
	}
	return tx.Exec(`
		INSERT INTO user_roles (user_uuid, role_id, created_at, updated_at)
		SELECT uuid, $1, NOW(), NOW() FROM users WHERE username = 'admin'
	`, roleID).Error
}

func mig_20260209110002_seed_default_admin_user_down(tx *gorm.DB) error {
	if err := tx.Exec(`DELETE FROM user_roles WHERE user_uuid IN (SELECT uuid FROM users WHERE username = 'admin')`).Error; err != nil {
		return err
	}
	return tx.Exec(`DELETE FROM users WHERE username = 'admin'`).Error
}
