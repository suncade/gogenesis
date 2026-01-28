package worker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	"github.com/insaneadinesia/gobang/gotel"
	"github.com/insaneadinesia/gobang/logger"
	"github.com/suncade/gogenesis/internal/container"
	"github.com/suncade/gogenesis/internal/pkg/worker"
	"go.opentelemetry.io/otel/propagation"
)

// TracingMiddleware extracts the tracing context from the payload and starts a span
func TracingMiddleware(next asynq.Handler) asynq.Handler {
	return asynq.HandlerFunc(func(ctx context.Context, task *asynq.Task) error {
		var payload worker.TaskPayload

		if err := json.Unmarshal(task.Payload(), &payload); err != nil {
			// Log error but proceed without tracing
			return next.ProcessTask(ctx, task)
		}

		// Extract trace context
		propagator := gotel.GetTextMapPropagator()
		ctx = propagator.Extract(ctx, propagation.MapCarrier(payload.Tracing))

		// Start span
		tracer := gotel.DefaultTracerProvider().Tracer("asynq-worker")
		spanName := fmt.Sprintf("WORKER %s", task.Type())
		ctx, span := tracer.Start(ctx, spanName)
		defer span.End()

		// Proceed with the task handling
		return next.ProcessTask(ctx, task)
	})
}

// SetLoggingMiddleware sets up logging context for worker tasks
func SetLoggingMiddleware(container *container.Container) asynq.MiddlewareFunc {
	return func(next asynq.Handler) asynq.Handler {
		return asynq.HandlerFunc(func(ctx context.Context, task *asynq.Task) error {
			cfg := container.Config
			ctxLogger := logger.Context{
				ServiceName:    cfg.AppName,
				ServiceVersion: cfg.AppVersion,
				ServicePort:    cfg.AppHTTPPort,
				ReqMethod:      "WORKER",
				ReqURI:         task.Type(),
				ReqBody:        task.Payload(),
			}

			// Inject logger context
			ctx = logger.InjectCtx(ctx, ctxLogger)

			return next.ProcessTask(ctx, task)
		})
	}
}
