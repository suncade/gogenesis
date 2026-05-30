package order

import (
	context "context"
	"errors"
	"net/http"

	orderpb "github.com/suncade/gogenesis/api/proto/order"
	pkgErrors "github.com/suncade/gogenesis/internal/pkg/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *handler) GetDetail(ctx context.Context, req *orderpb.GetOrderDetailRequest) (resp *orderpb.GetOrderDetailResponse, err error) {
	if err = req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid request: %v", err)
	}

	out, err := h.orderUsecase.GetDetail(ctx, req.GetUuid())
	if err != nil {
		var appErr *pkgErrors.ApplicationError
		if errors.As(err, &appErr) && appErr.Status == http.StatusNotFound {
			return nil, status.Error(codes.NotFound, appErr.Error())
		}
		return nil, status.Errorf(codes.Internal, "failed to get order detail: %v", err)
	}

	resp = &orderpb.GetOrderDetailResponse{
		Message: "Request Successfully Processed",
		Data: &orderpb.OrderData{
			Uuid:      out.UUID,
			Number:    out.Number,
			CreatedAt: out.CreatedAt,
			UpdatedAt: out.UpdatedAt,
		},
	}
	return
}
