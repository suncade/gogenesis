package gateway

import (
	"context"
	"fmt"
	"time"

	"github.com/insaneadinesia/gobang/gotel"
	"github.com/insaneadinesia/gobang/logger"
	"github.com/suncade/gogenesis/internal/container"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TracingMiddleware() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		// Start span
		tracer := gotel.DefaultTracerProvider().Tracer("grpc-server")
		ctx, span := tracer.Start(ctx, fmt.Sprintf("GRPC %s", info.FullMethod))
		defer span.End()

		return handler(ctx, req)
	}
}

func GRPCLoggingMiddleware(container *container.Container) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		start := time.Now()

		cfg := container.Config
		ctxLogger := logger.Context{
			ServiceName:    cfg.AppName,
			ServiceVersion: cfg.AppVersion,
			ServicePort:    cfg.AppGRPCPort,
			ReqMethod:      "GRPC",
			ReqURI:         info.FullMethod,
			ReqBody:        req,
		}

		ctx = logger.InjectCtx(ctx, ctxLogger)
		resp, err = handler(ctx, req)

		duration := time.Since(start)
		statusCode := codes.OK
		if err != nil {
			statusCode = status.Code(err)
			logger.Log.Error(ctx, "GRPC Request Error", err.Error())
		}

		ctxLogger.RespCode = int(statusCode)
		ctxLogger.RespBody = resp
		ctxLogger.RespTime = duration.String()

		ctx = logger.InjectCtx(ctx, ctxLogger)
		logger.Log.TDR(ctx)

		return resp, err
	}
}
