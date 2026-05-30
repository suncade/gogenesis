package role

import (
	"context"
	"errors"
	"fmt"

	"github.com/suncade/gogenesis/api/proto/role"
	roleApplication "github.com/suncade/gogenesis/internal/application/role"
	"github.com/suncade/gogenesis/internal/pkg/authctx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

func toProtoRoles(list []roleApplication.RoleResponse) []*role.RoleData {
	out := make([]*role.RoleData, len(list))
	for i := range list {
		out[i] = &role.RoleData{
			Id:   list[i].ID,
			Code: list[i].Code,
			Name: list[i].Name,
		}
	}
	return out
}

func (h *handler) ListRoles(ctx context.Context, req *role.ListRolesRequest) (*role.ListRolesResponse, error) {
	list, err := h.roleUsecase.ListRoles(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("list roles: %v", err))
	}
	return &role.ListRolesResponse{Roles: toProtoRoles(list)}, nil
}

func (h *handler) GetMyRoles(ctx context.Context, req *role.GetMyRolesRequest) (*role.GetMyRolesResponse, error) {
	userID, ok := authctx.UserID(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "not authenticated")
	}
	list, err := h.roleUsecase.GetMyRoles(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("get my roles: %v", err))
	}
	return &role.GetMyRolesResponse{Roles: toProtoRoles(list)}, nil
}

func (h *handler) GetUserRoles(ctx context.Context, req *role.GetUserRolesRequest) (*role.GetUserRolesResponse, error) {
	userUUID := req.GetUserUuid()
	currentID, ok := authctx.UserID(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "not authenticated")
	}
	// Normal can only read own roles
	if !authctx.HasRole(ctx, "admin") && userUUID != currentID {
		return nil, status.Error(codes.PermissionDenied, "can only read own roles")
	}
	list, err := h.roleUsecase.GetUserRoles(ctx, userUUID)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("get user roles: %v", err))
	}
	return &role.GetUserRolesResponse{Roles: toProtoRoles(list)}, nil
}

func (h *handler) SetUserRoles(ctx context.Context, req *role.SetUserRolesRequest) (*role.SetUserRolesResponse, error) {
	// Admin-only is enforced in auth_middleware
	if err := h.roleUsecase.SetUserRoles(ctx, req.GetUserUuid(), req.GetRoleIds()); err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("set user roles: %v", err))
	}
	return &role.SetUserRolesResponse{}, nil
}

// 角色本身的 CRUD，仅 admin 可操作（由 AuthMiddleware 保证）

func (h *handler) GetRole(ctx context.Context, req *role.GetRoleRequest) (*role.GetRoleResponse, error) {
	if req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid role id")
	}
	resp, err := h.roleUsecase.GetRole(ctx, req.GetId())
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "role not found")
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("get role: %v", err))
	}
	return &role.GetRoleResponse{Role: &role.RoleData{Id: resp.ID, Code: resp.Code, Name: resp.Name}}, nil
}

func (h *handler) CreateRole(ctx context.Context, req *role.CreateRoleRequest) (*role.CreateRoleResponse, error) {
	id, err := h.roleUsecase.CreateRole(ctx, req.GetCode(), req.GetName())
	if err != nil {
		// 若 DB 启用了 TranslateError，可再判断 errors.Is(err, gorm.ErrDuplicatedKey) -> AlreadyExists
		return nil, status.Error(codes.Internal, fmt.Sprintf("create role: %v", err))
	}
	return &role.CreateRoleResponse{Id: id}, nil
}

func (h *handler) UpdateRole(ctx context.Context, req *role.UpdateRoleRequest) (*role.UpdateRoleResponse, error) {
	if req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid role id")
	}
	resp, err := h.roleUsecase.UpdateRole(ctx, req.GetId(), req.GetCode(), req.GetName())
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "role not found")
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("update role: %v", err))
	}
	return &role.UpdateRoleResponse{Role: &role.RoleData{Id: resp.ID, Code: resp.Code, Name: resp.Name}}, nil
}

func (h *handler) DeleteRole(ctx context.Context, req *role.DeleteRoleRequest) (*role.DeleteRoleResponse, error) {
	if req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid role id")
	}
	if err := h.roleUsecase.DeleteRole(ctx, req.GetId()); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "role not found")
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("delete role: %v", err))
	}
	return &role.DeleteRoleResponse{}, nil
}
