package health_check

import (
	"context"

	"github.com/insaneadinesia/gobang/gotel"
	"github.com/suncade/gogenesis/internal/pkg/helper"
)

func (u *usecase) HealthCheck(ctx context.Context) (resp StatusCheck, err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	const (
		STATUS_OK    = "OK"
		STATUS_ERROR = "ERROR"
	)

	resp.DBStatus = STATUS_OK

	err = u.healthCheckRepository.PingDB(ctx)
	if err != nil {
		resp.DBStatus = STATUS_ERROR
		return
	}

	return
}
