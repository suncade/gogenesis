package user

import (
	"github.com/go-playground/validator/v10"
	"github.com/suncade/gogenesis/api/proto/user"
	userApplication "github.com/suncade/gogenesis/internal/application/user"
)

type handler struct {
	user.UnimplementedUserServiceServer
	userUsecase userApplication.UserUsecase
	validator   *validator.Validate
}

func NewHandler() *handler {
	return &handler{}
}

func (h *handler) SetUserUsecase(usecase userApplication.UserUsecase) *handler {
	h.userUsecase = usecase
	return h
}

func (h *handler) SetValidator(v *validator.Validate) *handler {
	h.validator = v
	return h
}

func (h *handler) Validate() user.UserServiceServer {
	if h.userUsecase == nil {
		panic("userUsecase is nil")
	}

	if h.validator == nil {
		panic("validator is nil")
	}

	return h
}
