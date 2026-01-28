package order

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/insaneadinesia/gobang/gotel"
	"github.com/suncade/gogenesis/internal/pkg/constants"
	pkgErrors "github.com/suncade/gogenesis/internal/pkg/errors"
	"github.com/suncade/gogenesis/internal/pkg/helper"
	"gorm.io/gorm"
)

func (u *usecase) Update(ctx context.Context, reqUUID string, req CreateUpdateOrderRequest) (err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	parseUUID, err := uuid.Parse(reqUUID)
	if err != nil {
		return
	}

	order, err := u.orderRepository.GetByUUID(ctx, parseUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = pkgErrors.New(http.StatusNotFound, constants.CODE_RECORD_NOT_FOUND, err)
		}

		return
	}

	order.Number = req.Number

	err = u.orderRepository.Update(ctx, &order)
	if err != nil {
		err = pkgErrors.New(http.StatusUnprocessableEntity, constants.CODE_UPDATE_ERROR, err)
		return
	}

	return
}
