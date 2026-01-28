package health_check

import (
	"context"

	"github.com/insaneadinesia/gobang/gotel"
	"github.com/suncade/gogenesis/api/proto/health_check"
	"github.com/suncade/gogenesis/internal/pkg/helper"
)

func (h *handler) HealthCheck(ctx context.Context, req *health_check.HealthCheckRequest) (*health_check.HealthCheckResponse, error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	status, err := h.healthCheckUsecase.HealthCheck(ctx)
	if err != nil {
		return &health_check.HealthCheckResponse{
			DbStatus: status.DBStatus,
		}, nil
	}

	return &health_check.HealthCheckResponse{
		DbStatus: status.DBStatus,
	}, nil
}
