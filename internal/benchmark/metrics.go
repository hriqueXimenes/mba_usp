package benchmark

import (
	"math"
	"sort"
	"time"
)

type Metrics struct {
	Count    int
	Success  int
	Errors   int
	Duration time.Duration

	MinLatency time.Duration
	MaxLatency time.Duration
	AvgLatency time.Duration

	P50 time.Duration
	P95 time.Duration
	P99 time.Duration

	Throughput float64
	ErrorRate  float64
	StdDev     time.Duration
}

type NamedMetrics struct {
	Name    string
	Metrics Metrics
}

func Calculate(r Result) Metrics {
	lat := make([]time.Duration, len(r.Latencies))
	copy(lat, r.Latencies)
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })

	var sum time.Duration
	for _, v := range lat {
		sum += v
	}

	avg := sum / time.Duration(len(lat))

	variance := 0.0
	for _, v := range lat {
		diff := float64(v - avg)
		variance += diff * diff
	}
	variance /= float64(len(lat))

	return Metrics{
		Count:    r.TotalRequests,
		Success:  r.Success,
		Errors:   r.Errors,
		Duration: r.Duration,

		MinLatency: lat[0],
		MaxLatency: lat[len(lat)-1],
		AvgLatency: avg,

		P50: percentile(lat, 50),
		P95: percentile(lat, 95),
		P99: percentile(lat, 99),

		Throughput: float64(r.TotalRequests) / r.Duration.Seconds(),
		ErrorRate:  float64(r.Errors) / float64(r.TotalRequests),
		StdDev:     time.Duration(math.Sqrt(variance)),
	}
}

func percentile(values []time.Duration, p int) time.Duration {
	if len(values) == 0 {
		return 0
	}
	index := int(math.Ceil(float64(p)/100*float64(len(values)))) - 1
	if index < 0 {
		index = 0
	}
	if index >= len(values) {
		index = len(values) - 1
	}
	return values[index]
}
