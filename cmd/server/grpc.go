package server

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"

	"github.com/spf13/cobra"
	"github.com/suncade/gogenesis/api/proto/health_check"
	"github.com/suncade/gogenesis/api/proto/user"
	"github.com/suncade/gogenesis/internal/container"
	"github.com/suncade/gogenesis/internal/interface/gateway"
	grpcHealthCheck "github.com/suncade/gogenesis/internal/interface/grpc/health_check"
	grpcUser "github.com/suncade/gogenesis/internal/interface/grpc/user"
	"github.com/suncade/gogenesis/internal/pkg/validator"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func NewGrpcServer() *cobra.Command {
	return &cobra.Command{
		Use:   "grpc",
		Short: "Run gRPC Server",
		Long:  "Run gRPC Server only (without HTTP Gateway)",
		Run: func(cmd *cobra.Command, args []string) {
			container := container.Setup()
			startGrpcService(container)
		},
	}
}

func startGrpcService(container *container.Container) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", container.Config.AppGRPCPort))
	if err != nil {
		panic(err)
	}

	// Inject dependency
	validator := validator.SetupValidator()
	userHandler := grpcUser.NewHandler().SetUserUsecase(container.UserUsecase).SetValidator(validator).Validate()
	healthCheckHandler := grpcHealthCheck.NewHandler().SetHealthCheckUsecase(container.HealthCheckUsecase).Validate()

	// Register service
	s := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			gateway.TracingMiddleware(),
			gateway.GRPCLoggingMiddleware(container),
		),
	)

	health_check.RegisterHealthCheckServiceServer(s, healthCheckHandler)
	user.RegisterUserServiceServer(s, userHandler)
	reflection.Register(s) // for grpc-cli testing, remove this for production

	log.Printf("gRPC server listening at %v\n", lis.Addr())

	// Start server
	go func() {
		if err := s.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("shutting down the server...")
	s.GracefulStop()
}
