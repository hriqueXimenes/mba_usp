package benchmark

import (
	"context"
	"sync"
	"time"
)

type Config struct {
	Requests    int
	Concurrency int
	Client      Client
}

type Client interface {
	Call(ctx context.Context) error
}

type Result struct {
	TotalRequests int
	Success       int
	Errors        int
	Duration      time.Duration
	Latencies     []time.Duration
}

func Run(cfg Config) Result {
	start := time.Now()

	jobs := make(chan struct{}, cfg.Requests)
	latencies := make([]time.Duration, 0, cfg.Requests)

	var mu sync.Mutex
	var wg sync.WaitGroup
	success := 0
	errors := 0

	for i := 0; i < cfg.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				t0 := time.Now()
				err := cfg.Client.Call(context.Background())
				latency := time.Since(t0)

				mu.Lock()
				latencies = append(latencies, latency)
				if err != nil {
					errors++
				} else {
					success++
				}
				mu.Unlock()
			}
		}()
	}

	for i := 0; i < cfg.Requests; i++ {
		jobs <- struct{}{}
	}
	close(jobs)

	wg.Wait()

	return Result{
		TotalRequests: cfg.Requests,
		Success:       success,
		Errors:        errors,
		Duration:      time.Since(start),
		Latencies:     latencies,
	}
}
