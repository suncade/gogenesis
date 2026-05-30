package user

import (
	"github.com/suncade/gogenesis/internal/pkg/pagination"
)

type CreateUpdateUserRequest struct {
	Name                string
	Username            string
	Email               string
	Password            string
	PasswordConfirm     string
	RoleIDs             []int64
	OldPassword         string
	NewPassword         string
	NewPasswordConfirm  string
}

type GetAllUserRequest struct {
	Name     string
	Username string
	Email    string
	Page     int
	PerPage  int
}

type GetAllUserResponse struct {
	Users      []UserResponse
	Pagination pagination.PaginationResponse
}

type UserResponse struct {
	UUID      string
	Name      string
	Username  string
	Email     string
	CreatedAt string
	UpdatedAt string
}

type UserDetailResponse struct {
	UserResponse
}

type CreateUserResponse struct {
	UUID string
}

type CreatedUserPayload struct {
	UUID string
}
