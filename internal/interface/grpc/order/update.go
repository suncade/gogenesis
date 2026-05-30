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

func (h *handler) Update(ctx context.Context, req *orderpb.UpdateOrderRequest) (resp *orderpb.UpdateDeleteOrderResponse, err error) {
	if err = req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid request: %v", err)
	}

	in := orderApplication.CreateUpdateOrderRequest{
		Number: req.GetNumber(),
	}

	err = h.orderUsecase.Update(ctx, req.GetUuid(), in)
	if err != nil {
		var appErr *pkgErrors.ApplicationError
		if errors.As(err, &appErr) {
			if appErr.Status == http.StatusNotFound {
				return nil, status.Error(codes.NotFound, appErr.Error())
			}
			if appErr.Status == http.StatusUnprocessableEntity {
				return nil, status.Error(codes.Internal, appErr.Error())
			}
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to update order: %v", err))
	}

	resp = &orderpb.UpdateDeleteOrderResponse{
		Message: "Request Successfully Processed",
	}
	return
}
