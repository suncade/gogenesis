package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/suncade/gogenesis/cmd/server"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "gogenesis",
	Short: "Gogenesis - Proto-First Go Framework",
	Long:  `Gogenesis - A modern Go microservices framework based on Protocol Buffers, gRPC Gateway, and OpenAPI 3.0.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	// Add subcommands
	rootCmd.AddCommand(server.NewGatewayServer())
	rootCmd.AddCommand(server.NewGrpcServer())
	rootCmd.AddCommand(server.NewWorkerServer())

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize()
}
