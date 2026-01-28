package health_check

import (
	"github.com/suncade/gogenesis/api/proto/health_check"
	healthCheckApplication "github.com/suncade/gogenesis/internal/application/health_check"
)

type handler struct {
	health_check.UnimplementedHealthCheckServiceServer
	healthCheckUsecase healthCheckApplication.HealthCheckUsecase
}

func NewHandler() *handler {
	return &handler{}
}

func (h *handler) SetHealthCheckUsecase(usecase healthCheckApplication.HealthCheckUsecase) *handler {
	h.healthCheckUsecase = usecase
	return h
}

func (h *handler) Validate() health_check.HealthCheckServiceServer {
	if h.healthCheckUsecase == nil {
		panic("healthCheckUsecase is nil")
	}

	return h
}
