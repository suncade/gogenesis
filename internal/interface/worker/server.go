package worker

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/hibiken/asynq"
	"github.com/suncade/gogenesis/internal/container"
)

func StartWorkerService(container *container.Container) {
	cfg := container.Config

	server := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort),
			Password: cfg.RedisPassword,
		},
		asynq.Config{
			Concurrency: 10,
			ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
				retried, _ := asynq.GetRetryCount(ctx)
				maxRetry, _ := asynq.GetMaxRetry(ctx)

				if retried >= maxRetry {
					log.Printf("Task %s failed after %d retries: %v\n", task.Type(), maxRetry, err)
					// DO SOMETHING WHEN MAX RETRY REACHED (e.g., send alert, log to dead letter queue)
					return
				}
			}),
		},
	)

	log.Println("Worker service is running...")

	// Start server in background
	go func() {
		if err := server.Run(SetupHandler(container)); err != nil {
			log.Fatalf("Failed to start worker server: %v\n", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("Shutting down worker server...")
	server.Shutdown()
}
