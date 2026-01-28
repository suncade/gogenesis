package user

import (
	context "context"
	"fmt"

	"github.com/suncade/gogenesis/api/proto/user"
	userApplication "github.com/suncade/gogenesis/internal/application/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *handler) GetAll(ctx context.Context, req *user.GetAllUserRequest) (resp *user.GetAllUserResponse, err error) {
	in := userApplication.GetAllUserRequest{
		Name:     req.GetName(),
		Username: req.GetUsername(),
		Email:    req.GetEmail(),
		Page:     int(req.GetPage()),
		PerPage:  int(req.GetPerPage()),
	}

	out, err := h.userUsecase.GetAll(ctx, in)
	if err != nil {
		err = status.Errorf(codes.Internal, fmt.Sprintf("failed to get all user: %v", err))
		return
	}

	resp = &user.GetAllUserResponse{
		Message: "Request Successfully Processed",
		Data: &user.GetAllUserData{
			Users: []*user.UserData{},
			Pagination: &user.PaginationData{
				Page:       int32(out.Pagination.Page),
				PerPage:    int32(out.Pagination.PerPage),
				PageCount:  int32(out.Pagination.PageCount),
				TotalCount: out.Pagination.TotalCount,
			},
		},
	}

	for _, u := range out.Users {
		resp.Data.Users = append(resp.Data.Users, &user.UserData{
			Uuid:      u.UUID,
			Name:      u.Name,
			Username:  u.Username,
			Email:     u.Email,
			CreatedAt: u.CreatedAt,
			UpdatedAt: u.UpdatedAt,
		})
	}

	return
}
