package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/suncade/gogenesis/internal/domain/entity"
)

type UserRole interface {
	GetRolesByUserUUID(ctx context.Context, userUUID uuid.UUID) ([]entity.Role, error)
	SetRolesForUser(ctx context.Context, userUUID uuid.UUID, roleIDs []int64) error
}
