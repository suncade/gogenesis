package order

import (
	orderpb "github.com/suncade/gogenesis/api/proto/order"
	orderApplication "github.com/suncade/gogenesis/internal/application/order"
)

type handler struct {
	orderpb.UnimplementedOrderServiceServer
	orderUsecase orderApplication.OrderUsecase
}

func NewHandler() *handler {
	return &handler{}
}

func (h *handler) SetOrderUsecase(usecase orderApplication.OrderUsecase) *handler {
	h.orderUsecase = usecase
	return h
}

func (h *handler) Validate() orderpb.OrderServiceServer {
	if h.orderUsecase == nil {
		panic("orderUsecase is nil")
	}
	return h
}
