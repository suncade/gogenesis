package order

import (
	context "context"
	"errors"
	"fmt"
	"net/http"

	orderpb "github.com/suncade/gogenesis/api/proto/order"
	orderApplication "github.com/suncade/gogenesis/internal/application/order"
	pkgErrors "github.com/suncade/gogenesis/internal/pkg/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *handler) Create(ctx context.Context, req *orderpb.CreateOrderRequest) (resp *orderpb.CreateOrderResponse, err error) {
	if err = req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid request: %v", err)
	}

	in := orderApplication.CreateUpdateOrderRequest{
		Number: req.GetNumber(),
	}

	uuid, err := h.orderUsecase.Create(ctx, in)
	if err != nil {
		var appErr *pkgErrors.ApplicationError
		if errors.As(err, &appErr) {
			switch appErr.Status {
			case http.StatusBadRequest:
				return nil, status.Error(codes.InvalidArgument, appErr.Error())
			case http.StatusUnprocessableEntity:
				return nil, status.Error(codes.Internal, appErr.Error())
			}
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to create order: %v", err))
	}

	resp = &orderpb.CreateOrderResponse{
		Message: "Request Successfully Processed",
		Uuid:    uuid,
	}
	return
}
