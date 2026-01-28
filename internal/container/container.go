package container

import (
	"fmt"

	"github.com/insaneadinesia/gobang/gotel"
	"github.com/insaneadinesia/gobang/logger"
	"github.com/suncade/gogenesis/internal/application/health_check"
	"github.com/suncade/gogenesis/internal/application/order"
	"github.com/suncade/gogenesis/internal/application/user"
	"github.com/suncade/gogenesis/internal/config"
	"github.com/suncade/gogenesis/internal/infrastructure/database"
	"github.com/suncade/gogenesis/internal/infrastructure/messaging"
)

type Container struct {
	Config             config.Config
	HealthCheckUsecase health_check.HealthCheckUsecase
	OrderUsecase       order.OrderUsecase
	UserUsecase        user.UserUsecase
}

func Setup() *Container {
	// Load Config
	cfg := config.Load()

	// Setup Driver
	db, err := database.NewPostgresDatabase(cfg)
	if err != nil {
		panic(fmt.Sprintf("failed to connect database: %v", err))
	}
	asynqClient := messaging.NewAsynqClient(cfg)

	// Setup Tools
	logger.NewLogger(logger.Option{
		IsEnable:            cfg.LoggerEnable,
		EnableStackTrace:    cfg.LoggerEnableStackTrace,
		EnableMaskingFields: cfg.LoggerEnableMasking,
		MaskingFields:       cfg.LoggerMaskingFields,
	})

	gotel.NewOtelWithJaegerExporter(cfg.AppName, gotel.OtelWithJaegerOption{
		Endpoint: cfg.JaegerEndpoint,
	})

	// Setup Repository
	healthCheckRepository := database.NewHealthCheckRepository(db)
	orderRepository := database.NewOrderRepository(db)
	userRepository := database.NewUserRepository(db)

	// Setup Usecase
	healthCheckUsecase := health_check.NewUsecase().SetHealthCheckRepository(healthCheckRepository).Validate()
	orderUsecase := order.NewUsecase().SetOrderRepository(orderRepository).Validate()
	userUsecase := user.NewUsecase().SetUserRepository(userRepository).SetAsynqClient(asynqClient).Validate()

	return &Container{
		Config:             cfg,
		HealthCheckUsecase: healthCheckUsecase,
		OrderUsecase:       orderUsecase,
		UserUsecase:        userUsecase,
	}
}
