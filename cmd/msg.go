package cmd

import (
	"context"
	"hriqueXimenes/mba_usp/internal/benchmark"
	"hriqueXimenes/mba_usp/internal/msgbench"
	"time"

	"github.com/spf13/cobra"
)

var msgCmd = &cobra.Command{
	Use:   "msg",
	Short: "Run MSG benchmark",
	RunE: func(cmd *cobra.Command, args []string) error {
		benchmark.Print("MSG", calculateMsgMetrics())
		return nil
	},
}

func calculateMsgMetrics() benchmark.Metrics {
	// Initialize messaging client
	client, err := msgbench.NewClient("amqp://guest:guest@localhost:5672/", "test-queue")
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_ = client.Call(ctx)

	// Run benchmark
	result := benchmark.Run(benchmark.Config{
		Requests:    10000,
		Concurrency: 50,
		Client:      client,
	})

	return benchmark.Calculate(result)
}
