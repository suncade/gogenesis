package gateway

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/suncade/gogenesis/api/proto/audit_log"
	"github.com/suncade/gogenesis/api/proto/auth"
	"github.com/suncade/gogenesis/api/proto/health_check"
	"github.com/suncade/gogenesis/api/proto/order"
	"github.com/suncade/gogenesis/api/proto/role"
	"github.com/suncade/gogenesis/api/proto/user"
	"github.com/suncade/gogenesis/internal/container"
	grpcAuditLog "github.com/suncade/gogenesis/internal/interface/grpc/audit_log"
	grpcAuth "github.com/suncade/gogenesis/internal/interface/grpc/auth"
	grpcHealthCheck "github.com/suncade/gogenesis/internal/interface/grpc/health_check"
	grpcOrder "github.com/suncade/gogenesis/internal/interface/grpc/order"
	grpcRole "github.com/suncade/gogenesis/internal/interface/grpc/role"
	grpcUser "github.com/suncade/gogenesis/internal/interface/grpc/user"
	"github.com/suncade/gogenesis/internal/pkg/validator"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

func StartGatewayService(container *container.Container) {
	// Start gRPC server in background
	grpcAddr := fmt.Sprintf(":%d", container.Config.AppGRPCPort)
	grpcServer := startGRPCServer(grpcAddr, container)

	// Start Gateway server
	gatewayAddr := fmt.Sprintf(":%d", container.Config.AppHTTPPort)
	httpServer := startGatewayServer(gatewayAddr, grpcAddr, container)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("shutting down the servers...")

	// Graceful shutdown HTTP server
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("HTTP server shutdown error: %v\n", err)
	}

	// Graceful shutdown gRPC server
	grpcServer.GracefulStop()
}

func startGRPCServer(addr string, container *container.Container) *grpc.Server {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		panic(err)
	}

	// Inject dependency
	validator := validator.SetupValidator()
	userHandler := grpcUser.NewHandler().SetUserUsecase(container.UserUsecase).SetValidator(validator).Validate()
	authHandler := grpcAuth.NewHandler().SetAuthUsecase(container.AuthUsecase).Validate()
	roleHandler := grpcRole.NewHandler().SetRoleUsecase(container.RoleUsecase).Validate()
	auditLogHandler := grpcAuditLog.NewHandler().SetAuditLogUsecase(container.AuditLogUsecase).Validate()
	orderHandler := grpcOrder.NewHandler().SetOrderUsecase(container.OrderUsecase).Validate()
	healthCheckHandler := grpcHealthCheck.NewHandler().SetHealthCheckUsecase(container.HealthCheckUsecase).Validate()

	// Register service
	s := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			TracingMiddleware(),
			GRPCLoggingMiddleware(container),
			AuthMiddleware(container),
			AuditInterceptor(container),
		),
	)

	// Note: This will work after running: make proto-gen-all
	health_check.RegisterHealthCheckServiceServer(s, healthCheckHandler)
	auth.RegisterAuthServiceServer(s, authHandler)
	role.RegisterRoleServiceServer(s, roleHandler)
	audit_log.RegisterAuditLogServiceServer(s, auditLogHandler)
	order.RegisterOrderServiceServer(s, orderHandler)
	user.RegisterUserServiceServer(s, userHandler)
	reflection.Register(s) // for grpc-cli testing, remove this for production

	log.Printf("gRPC server listening at %v\n", lis.Addr())

	// Start server
	go func() {
		if err := s.Serve(lis); err != nil {
			log.Fatalf("failed to serve gRPC: %v\n", err)
		}
	}()

	return s
}

func startGatewayServer(gatewayAddr, grpcAddr string, container *container.Container) *http.Server {
	ctx := context.Background()

	// Create gRPC connection
	conn, err := grpc.DialContext(
		ctx,
		grpcAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		panic(err)
	}

	// Create Gateway mux
	mux := runtime.NewServeMux(
		runtime.WithErrorHandler(ErrorHandler),
	)

	// Register services
	if err := health_check.RegisterHealthCheckServiceHandler(ctx, mux, conn); err != nil {
		panic(err)
	}
	if err := auth.RegisterAuthServiceHandler(ctx, mux, conn); err != nil {
		panic(err)
	}
	if err := role.RegisterRoleServiceHandler(ctx, mux, conn); err != nil {
		panic(err)
	}
	if err := audit_log.RegisterAuditLogServiceHandler(ctx, mux, conn); err != nil {
		panic(err)
	}
	if err := order.RegisterOrderServiceHandler(ctx, mux, conn); err != nil {
		panic(err)
	}
	if err := user.RegisterUserServiceHandler(ctx, mux, conn); err != nil {
		panic(err)
	}

	// Create root mux to combine Gateway routes and docs routes
	rootMux := http.NewServeMux()

	// Setup documentation routes (OpenAPI JSON and Swagger UI)
	setupDocsRoutes(rootMux)

	// Mount Gateway mux at root (must be last to avoid overriding docs routes)
	rootMux.Handle("/", mux)

	// Setup HTTP server with middleware
	httpServer := &http.Server{
		Addr:    gatewayAddr,
		Handler: SetupMiddleware(rootMux, container),
	}

	log.Printf("Gateway server listening at %v\n", httpServer.Addr)

	// Start server
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to serve Gateway: %v\n", err)
		}
	}()

	return httpServer
}
