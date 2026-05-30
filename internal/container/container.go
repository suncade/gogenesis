package container

import (
	"fmt"
	"strings"

	"github.com/insaneadinesia/gobang/gotel"
	"github.com/insaneadinesia/gobang/logger"
	auditlogApplication "github.com/suncade/gogenesis/internal/application/auditlog"
	authApplication "github.com/suncade/gogenesis/internal/application/auth"
	"github.com/suncade/gogenesis/internal/application/health_check"
	"github.com/suncade/gogenesis/internal/application/order"
	roleApplication "github.com/suncade/gogenesis/internal/application/role"
	"github.com/suncade/gogenesis/internal/application/user"
	"github.com/suncade/gogenesis/internal/config"
	"github.com/suncade/gogenesis/internal/domain/port"
	"github.com/suncade/gogenesis/internal/infrastructure/auth"
	"github.com/suncade/gogenesis/internal/infrastructure/cache"
	"github.com/suncade/gogenesis/internal/infrastructure/database"
	"github.com/suncade/gogenesis/internal/infrastructure/messaging"
)

type Container struct {
	Config             config.Config
	HealthCheckUsecase health_check.HealthCheckUsecase
	OrderUsecase       order.OrderUsecase
	UserUsecase        user.UserUsecase
	RoleUsecase        roleApplication.RoleUsecase
	AuthUsecase        authApplication.AuthUsecase
	AuditLogUsecase    auditlogApplication.AuditLogUsecase
	TokenManager       port.TokenManager
	TokenStore         port.TokenStore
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
	redisAuthClient := cache.NewRedisClient(cfg)

	// Setup Tools
	logger.NewLogger(logger.Option{
		IsEnable:            cfg.LoggerEnable,
		EnableStackTrace:    cfg.LoggerEnableStackTrace,
		EnableMaskingFields: cfg.LoggerEnableMasking,
		MaskingFields:       cfg.LoggerMaskingFields,
	})

	if strings.TrimSpace(cfg.JaegerEndpoint) != "" {
		gotel.NewOtelWithJaegerExporter(cfg.AppName, gotel.OtelWithJaegerOption{
			Endpoint: cfg.JaegerEndpoint,
		})
	}

	// Setup Repository
	healthCheckRepository := database.NewHealthCheckRepository(db)
	orderRepository := database.NewOrderRepository(db)
	userRepository := database.NewUserRepository(db)
	roleRepository := database.NewRoleRepository(db)
	userRoleRepository := database.NewUserRoleRepository(db)

	// Setup Usecase
	healthCheckUsecase := health_check.NewUsecase().SetHealthCheckRepository(healthCheckRepository).Validate()
	orderUsecase := order.NewUsecase().SetOrderRepository(orderRepository).Validate()
	userUsecase := user.NewUsecase().
		SetUserRepository(userRepository).
		SetUserRoleRepository(userRoleRepository).
		SetAsynqClient(asynqClient).
		Validate()

	roleUsecase := roleApplication.NewUsecase().
		SetRoleRepository(roleRepository).
		SetUserRoleRepository(userRoleRepository).
		Validate()

	tokenManager := auth.NewJWTManager(cfg)
	tokenStore := auth.NewTokenStore(redisAuthClient)

	authUsecase := authApplication.NewUsecase().
		SetConfig(cfg).
		SetUserRepository(userRepository).
		SetUserRoleRepository(userRoleRepository).
		SetTokenManager(tokenManager).
		SetTokenStore(tokenStore).
		Validate()

	auditLogRepository := database.NewAuditLogRepository(db)
	auditLogUsecase := auditlogApplication.NewUsecase().
		SetAuditLogRepository(auditLogRepository).
		Validate()

	return &Container{
		Config:             cfg,
		HealthCheckUsecase: healthCheckUsecase,
		OrderUsecase:       orderUsecase,
		UserUsecase:        userUsecase,
		RoleUsecase:        roleUsecase,
		AuthUsecase:        authUsecase,
		AuditLogUsecase:    auditLogUsecase,
		TokenManager:       tokenManager,
		TokenStore:         tokenStore,
	}
}
