package order

import (
	"context"
	"net/http"

	"github.com/insaneadinesia/gobang/gotel"
	"github.com/suncade/gogenesis/internal/domain/entity"
	"github.com/suncade/gogenesis/internal/pkg/constants"
	pkgErrors "github.com/suncade/gogenesis/internal/pkg/errors"
	"github.com/suncade/gogenesis/internal/pkg/helper"
)

func (u *usecase) Create(ctx context.Context, req CreateUpdateOrderRequest) (uuid string, err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	order := entity.Order{
		Number: req.Number,
	}

	err = u.orderRepository.Create(ctx, &order)
	if err != nil {
		err = pkgErrors.New(http.StatusUnprocessableEntity, constants.CODE_CREATE_ERROR, err)
		return "", err
	}

	return order.UUID.String(), nil
}
