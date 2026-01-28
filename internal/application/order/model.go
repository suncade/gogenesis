package order

import (
	"github.com/suncade/gogenesis/internal/pkg/pagination"
)

type CreateUpdateOrderRequest struct {
	Number string
}

type GetAllOrderRequest struct {
	Number  string
	Page    int
	PerPage int
}

type GetAllOrderResponse struct {
	Orders     []OrderResponse
	Pagination pagination.PaginationResponse
}

type OrderResponse struct {
	UUID      string
	Number    string
	CreatedAt string
	UpdatedAt string
}

type OrderDetailResponse struct {
	OrderResponse
}
