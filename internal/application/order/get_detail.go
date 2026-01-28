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

func (u *usecase) GetDetail(ctx context.Context, reqUUID string) (resp OrderDetailResponse, err error) {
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

	resp = OrderDetailResponse{
		OrderResponse: OrderResponse{
			UUID:      order.UUID.String(),
			Number:    order.Number,
			CreatedAt: order.CreatedAt.Format("2006-01-02T15:04:05Z0700"),
			UpdatedAt: order.UpdatedAt.Format("2006-01-02T15:04:05Z0700"),
		},
	}

	return
}
