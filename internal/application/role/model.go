package role

import "github.com/suncade/gogenesis/internal/domain/entity"

type RoleResponse struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

func toRoleResponse(e entity.Role) RoleResponse {
	return RoleResponse{ID: e.ID, Code: e.Code, Name: e.Name}
}

func toRoleResponses(list []entity.Role) []RoleResponse {
	out := make([]RoleResponse, len(list))
	for i := range list {
		out[i] = toRoleResponse(list[i])
	}
	return out
}
