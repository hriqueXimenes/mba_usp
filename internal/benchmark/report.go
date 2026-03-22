package benchmark

import (
	"fmt"
	"sort"
	"time"
)

func PrintComparison(results []NamedMetrics) {
	fmt.Println("=============================================================")
	fmt.Println("               Benchmark Comparison Summary")
	fmt.Println("=============================================================\n")

	// Sort by throughput (descending: most performant first)
	sort.Slice(results, func(i, j int) bool {
		return results[i].Metrics.Throughput > results[j].Metrics.Throughput
	})

	fmt.Printf(
		"%-12s %-20s %-10s %-10s %-10s %-10s\n",
		"Protocol",
		"Throughput(req/s)",
		"Avg(ms)",
		"P95(ms)",
		"P99(ms)",
		"Error(%)",
	)

	fmt.Println("---------------------------------------------------------------------")

	for _, r := range results {
		m := r.Metrics
		fmt.Printf(
			"%-12s %-20.2f %-10.2f %-10.2f %-10.2f %-10.2f\n",
			r.Name,
			m.Throughput,
			toMs(m.AvgLatency),
			toMs(m.P95),
			toMs(m.P99),
			m.ErrorRate*100,
		)
	}

	fmt.Println()
}

func Print(name string, m Metrics) {
	fmt.Println("====================================")
	fmt.Printf(" Benchmark Results — %s\n", name)
	fmt.Println("====================================\n")

	fmt.Printf("Requests:        %d\n", m.Count)
	fmt.Printf("Successful:      %d\n", m.Success)
	fmt.Printf("Errors:          %d\n", m.Errors)
	fmt.Printf("Total time:      %v\n", m.Duration)
	fmt.Printf("Throughput:      %.2f req/s\n", m.Throughput)
	fmt.Printf("Error rate:      %.2f%%\n\n", m.ErrorRate*100)

	fmt.Println("Latency (ms):")
	fmt.Printf("  Min:           %.2f\n", toMs(m.MinLatency))
	fmt.Printf("  Avg:           %.2f\n", toMs(m.AvgLatency))
	fmt.Printf("  P50:           %.2f\n", toMs(m.P50))
	fmt.Printf("  P90:           %.2f\n", toMs(m.P95))
	fmt.Printf("  P99:           %.2f\n", toMs(m.P99))
	fmt.Printf("  Max:           %.2f\n\n", toMs(m.MaxLatency))

	fmt.Printf("Std deviation:   %.2f ms\n", toMs(m.StdDev))
}

func toMs(d time.Duration) float64 {
	return float64(d.Nanoseconds()) / 1e6
}
