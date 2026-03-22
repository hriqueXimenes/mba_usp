package cmd

import (
	"hriqueXimenes/mba_usp/internal/benchmark"
	"hriqueXimenes/mba_usp/internal/httpbench"

	"github.com/spf13/cobra"
)

var httpCmd = &cobra.Command{
	Use:   "http",
	Short: "Run HTTP benchmark",
	RunE: func(cmd *cobra.Command, args []string) error {
		benchmark.Print("HTTP", calculateHttpMetrics())
		return nil
	},
}

func calculateHttpMetrics() benchmark.Metrics {
	server := httpbench.StartServer(":9000")
	defer server.Shutdown()

	client := httpbench.NewClient("http://localhost:9000/ping")

	result := benchmark.Run(benchmark.Config{
		Requests:    10000,
		Concurrency: 50,
		Client:      client,
	})

	metrics := benchmark.Calculate(result)
	return metrics
}
