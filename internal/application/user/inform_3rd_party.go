package user

import (
	"context"

	"github.com/insaneadinesia/gobang/gotel"
	"github.com/insaneadinesia/gobang/logger"
	"github.com/suncade/gogenesis/internal/pkg/helper"
)

func (u *usecase) Inform3rdParty(ctx context.Context, req CreatedUserPayload) (err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	// DO SOMETHING
	logger.Log.Info(ctx, "Inform 3rd Party...", req)

	return
}
