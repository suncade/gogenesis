package order

import (
	context "context"
	"errors"
	"fmt"
	"net/http"

	orderpb "github.com/suncade/gogenesis/api/proto/order"
	pkgErrors "github.com/suncade/gogenesis/internal/pkg/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *handler) Delete(ctx context.Context, req *orderpb.DeleteOrderRequest) (resp *orderpb.UpdateDeleteOrderResponse, err error) {
	if err = req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid request: %v", err)
	}

	err = h.orderUsecase.Delete(ctx, req.GetUuid())
	if err != nil {
		var appErr *pkgErrors.ApplicationError
		if errors.As(err, &appErr) && appErr.Status == http.StatusNotFound {
			return nil, status.Error(codes.NotFound, appErr.Error())
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to delete order: %v", err))
	}

	resp = &orderpb.UpdateDeleteOrderResponse{
		Message: "Request Successfully Processed",
	}
	return
}
