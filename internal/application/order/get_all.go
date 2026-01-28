package order

import (
	"context"

	"github.com/insaneadinesia/gobang/gotel"
	"github.com/suncade/gogenesis/internal/domain/repository"
	"github.com/suncade/gogenesis/internal/pkg/helper"
	"github.com/suncade/gogenesis/internal/pkg/pagination"
	"golang.org/x/sync/errgroup"
)

func (u *usecase) GetAll(ctx context.Context, req GetAllOrderRequest) (resp GetAllOrderResponse, err error) {
	ctx, span := gotel.DefaultTracer().Start(ctx, helper.GetFuncName())
	defer span.End()

	if req.Page == 0 {
		req.Page = 1
	}
	if req.PerPage == 0 {
		req.PerPage = 20
	}

	filter := repository.OrderFilter{
		Number: req.Number,
		Limit:  req.PerPage,
		Offset: (req.Page - 1) * req.PerPage,
	}

	g := new(errgroup.Group)

	g.Go(func() (err error) {
		orders, err := u.orderRepository.GetAll(ctx, filter)
		if err != nil {
			return
		}

		if len(orders) == 0 {
			resp.Orders = []OrderResponse{}
		}

		for _, o := range orders {
			resp.Orders = append(resp.Orders, OrderResponse{
				UUID:      o.UUID.String(),
				Number:    o.Number,
				CreatedAt: o.CreatedAt.Format("2006-01-02T15:04:05Z0700"),
				UpdatedAt: o.UpdatedAt.Format("2006-01-02T15:04:05Z0700"),
			})
		}

		return
	})

	g.Go(func() (err error) {
		total, err := u.orderRepository.CountTotal(ctx, filter)
		if err != nil {
			return
		}

		resp.Pagination = pagination.GeneratePaginationResponse(req.PerPage, req.Page, total)
		return
	})

	if err = g.Wait(); err != nil {
		return
	}

	return
}
