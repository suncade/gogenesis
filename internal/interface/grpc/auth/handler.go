package auth

import (
	"github.com/suncade/gogenesis/api/proto/auth"
	authApplication "github.com/suncade/gogenesis/internal/application/auth"
)

type handler struct {
	auth.UnimplementedAuthServiceServer
	authUsecase authApplication.AuthUsecase
}

func NewHandler() *handler {
	return &handler{}
}

func (h *handler) SetAuthUsecase(u authApplication.AuthUsecase) *handler {
	h.authUsecase = u
	return h
}

func (h *handler) Validate() auth.AuthServiceServer {
	if h.authUsecase == nil {
		panic("authUsecase is nil")
	}
	return h
}
