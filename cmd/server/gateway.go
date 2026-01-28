package server

import (
	"github.com/spf13/cobra"
	"github.com/suncade/gogenesis/internal/container"
	"github.com/suncade/gogenesis/internal/interface/gateway"
)

func NewGatewayServer() *cobra.Command {
	return &cobra.Command{
		Use:   "gateway",
		Short: "Run gRPC Gateway Server (HTTP + gRPC)",
		Long:  "Run gRPC Gateway Server that provides HTTP/REST API via gRPC Gateway",
		Run: func(cmd *cobra.Command, args []string) {
			container := container.Setup()
			gateway.StartGatewayService(container)
		},
	}
}
