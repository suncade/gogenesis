package order

import (
	context "context"

	orderpb "github.com/suncade/gogenesis/api/proto/order"
	orderApplication "github.com/suncade/gogenesis/internal/application/order"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *handler) GetAll(ctx context.Context, req *orderpb.GetAllOrderRequest) (resp *orderpb.GetAllOrderResponse, err error) {
	in := orderApplication.GetAllOrderRequest{
		Number:  req.GetNumber(),
		Page:    int(req.GetPage()),
		PerPage: int(req.GetPerPage()),
	}

	out, err := h.orderUsecase.GetAll(ctx, in)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get orders: "+err.Error())
	}

	resp = &orderpb.GetAllOrderResponse{
		Message: "Request Successfully Processed",
		Data: &orderpb.GetAllOrderData{
			Orders: []*orderpb.OrderData{},
			Pagination: &orderpb.PaginationData{
				Page:       int32(out.Pagination.Page),
				PerPage:    int32(out.Pagination.PerPage),
				PageCount:  int32(out.Pagination.PageCount),
				TotalCount: out.Pagination.TotalCount,
			},
		},
	}
	for _, o := range out.Orders {
		resp.Data.Orders = append(resp.Data.Orders, &orderpb.OrderData{
			Uuid:      o.UUID,
			Number:    o.Number,
			CreatedAt: o.CreatedAt,
			UpdatedAt: o.UpdatedAt,
		})
	}
	return
}
