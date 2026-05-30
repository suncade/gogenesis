package order

import (
	"context"

	"github.com/suncade/gogenesis/internal/domain/repository"
)

type OrderUsecase interface {
	Create(ctx context.Context, req CreateUpdateOrderRequest) (uuid string, err error)
	GetAll(ctx context.Context, req GetAllOrderRequest) (resp GetAllOrderResponse, err error)
	GetDetail(ctx context.Context, reqUUID string) (resp OrderDetailResponse, err error)
	Update(ctx context.Context, reqUUID string, req CreateUpdateOrderRequest) (err error)
	Delete(ctx context.Context, reqUUID string) (err error)
}

type usecase struct {
	orderRepository repository.Order
}

func NewUsecase() *usecase {
	return &usecase{}
}

func (u *usecase) SetOrderRepository(repo repository.Order) *usecase {
	u.orderRepository = repo
	return u
}

func (u *usecase) Validate() OrderUsecase {
	if u.orderRepository == nil {
		panic("orderRepository is nil")
	}
	return u
}
