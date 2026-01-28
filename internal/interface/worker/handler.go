package worker

import (
	"context"
	"encoding/json"

	"github.com/hibiken/asynq"
	"github.com/insaneadinesia/gobang/logger"
	"github.com/suncade/gogenesis/internal/container"
	"github.com/suncade/gogenesis/internal/interface/worker/user"
	"github.com/suncade/gogenesis/internal/pkg/constants"
	"github.com/suncade/gogenesis/internal/pkg/worker"
)

func SetupHandler(container *container.Container) *asynq.ServeMux {
	userWorker := user.NewHandler().SetUserUsecase(container.UserUsecase).Validate()

	mux := asynq.NewServeMux()

	mux.Use(TracingMiddleware)
	mux.Use(SetLoggingMiddleware(container))

	mux.HandleFunc(constants.QUEUE_USER_CREATED, Execute(userWorker.InformUserCreated))

	return mux
}

// Execute extracts the original payload and executes the function
func Execute(f func(ctx context.Context, payload any) (err error)) asynq.HandlerFunc {
	return func(ctx context.Context, task *asynq.Task) (err error) {
		defer func() {
			if err != nil {
				logger.Log.Error(ctx, "Worker Task Error", err.Error())
			}

			logger.Log.TDR(ctx)
		}()

		var payload worker.TaskPayload
		if err = json.Unmarshal(task.Payload(), &payload); err != nil {
			return
		}

		err = f(ctx, payload.Data)

		return
	}
}
