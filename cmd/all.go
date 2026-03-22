package cmd

import (
	"hriqueXimenes/mba_usp/internal/benchmark"

	"github.com/spf13/cobra"
)

var allCmd = &cobra.Command{
	Use:   "all",
	Short: "Run benchmark for all clients",
	RunE: func(cmd *cobra.Command, args []string) error {
		httpMetrics := calculateHttpMetrics()
		messageMetrics := calculateMsgMetrics()
		grpcMetrics := calculateGrpcMetrics()

		results := []benchmark.NamedMetrics{
			{Name: "HTTP", Metrics: httpMetrics},
			{Name: "MSG", Metrics: messageMetrics},
			{Name: "GRPC", Metrics: grpcMetrics},
		}

		benchmark.PrintComparison(results)
		return nil
	},
}
