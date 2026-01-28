package user

import (
	"github.com/suncade/gogenesis/internal/domain/entity"
)

func (u *usecase) mappingUserResponse(user entity.User) (result UserDetailResponse) {
	result = UserDetailResponse{
		UserResponse: UserResponse{
			UUID:      user.UUID.String(),
			Name:      user.Name,
			Username:  user.Username,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z0700"),
			UpdatedAt: user.UpdatedAt.Format("2006-01-02T15:04:05Z0700"),
		},
	}

	return
}
