package role

import (
	"github.com/suncade/gogenesis/api/proto/role"
	roleApplication "github.com/suncade/gogenesis/internal/application/role"
)

type handler struct {
	role.UnimplementedRoleServiceServer
	roleUsecase roleApplication.RoleUsecase
}

func NewHandler() *handler {
	return &handler{}
}

func (h *handler) SetRoleUsecase(u roleApplication.RoleUsecase) *handler {
	h.roleUsecase = u
	return h
}

func (h *handler) Validate() role.RoleServiceServer {
	if h.roleUsecase == nil {
		panic("roleUsecase is nil")
	}
	return h
}
