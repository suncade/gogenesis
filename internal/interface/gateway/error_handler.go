package gateway

import (
	"context"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ErrorHandler(ctx context.Context, mux *runtime.ServeMux, marshaler runtime.Marshaler, w http.ResponseWriter, r *http.Request, err error) {
	// Convert gRPC status to HTTP status
	s, ok := status.FromError(err)
	if !ok {
		s = status.New(codes.Internal, err.Error())
	}

	httpStatus := runtime.HTTPStatusFromCode(s.Code())

	// Create error response
	errorBody := map[string]interface{}{
		"error":   s.Message(),
		"code":    s.Code().String(),
		"message": s.Message(),
	}

	w.Header().Set("Content-Type", marshaler.ContentType(errorBody))
	w.WriteHeader(httpStatus)
	_ = marshaler.NewEncoder(w).Encode(errorBody)
}
