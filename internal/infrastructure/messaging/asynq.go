package messaging

import (
	"fmt"

	"github.com/hibiken/asynq"
	"github.com/suncade/gogenesis/internal/config"
)

func NewAsynqClient(cfg config.Config) *asynq.Client {
	redisAddr := fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort)
	client := asynq.NewClient(asynq.RedisClientOpt{
		Addr:     redisAddr,
		Password: cfg.RedisPassword,
	})

	return client
}
