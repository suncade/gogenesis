package server

import (
	"github.com/spf13/cobra"
	"github.com/suncade/gogenesis/internal/container"
	"github.com/suncade/gogenesis/internal/interface/worker"
)

func NewWorkerServer() *cobra.Command {
	return &cobra.Command{
		Use:   "worker",
		Short: "Run Worker Server",
		Long:  "Run Worker Server for processing asynchronous tasks",
		Run: func(cmd *cobra.Command, args []string) {
			container := container.Setup()
			worker.StartWorkerService(container)
		},
	}
}
