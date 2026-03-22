package cmd

import (
	"hriqueXimenes/mba_usp/internal/benchmark"
	"hriqueXimenes/mba_usp/internal/grpcbench"

	"github.com/spf13/cobra"
)

var grpcCmd = &cobra.Command{
	Use:   "grpc",
	Short: "Run GRPC benchmark",
	RunE: func(cmd *cobra.Command, args []string) error {
		benchmark.Print("GRPC", calculateHttpMetrics())
		return nil
	},
}

func calculateGrpcMetrics() benchmark.Metrics {
	server := grpcbench.StartServer(":50051")
	defer server.Shutdown()

	client := grpcbench.NewClient("localhost:50051")
	defer client.Close()

	result := benchmark.Run(benchmark.Config{
		Requests:    10000,
		Concurrency: 50,
		Client:      client,
	})

	return benchmark.Calculate(result)
}
