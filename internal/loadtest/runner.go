// Package loadtest implements the load-testing engine: it fires a fixed
// number of HTTP requests at a target URL, spread across a fixed number of
// concurrent workers, and aggregates the resulting status codes into a
// Report. It is deliberately independent of the CLI layer (package main),
// which only parses flags and prints the Report.
package loadtest

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Config describes a single load test run.
type Config struct {
	URL         string
	Requests    int
	Concurrency int
	// Timeout bounds each individual HTTP request. Defaults to 30s when zero.
	Timeout time.Duration
}

// Run performs exactly cfg.Requests HTTP GET requests against cfg.URL,
// distributed across cfg.Concurrency concurrent workers, and returns the
// aggregated Report. The total number of requests performed is always
// exactly cfg.Requests, regardless of how cfg.Concurrency divides into it.
func Run(ctx context.Context, cfg Config) (Report, error) {
	if cfg.URL == "" {
		return Report{}, fmt.Errorf("url is required")
	}
	if cfg.Requests <= 0 {
		return Report{}, fmt.Errorf("requests must be greater than zero")
	}
	if cfg.Concurrency <= 0 {
		return Report{}, fmt.Errorf("concurrency must be greater than zero")
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	client := &http.Client{Timeout: timeout}

	// Buffering jobs by their full count (rather than streaming them)
	// keeps the producer side trivial and guarantees exactly cfg.Requests
	// jobs are ever created, independent of how fast workers drain them.
	jobs := make(chan struct{}, cfg.Requests)
	for i := 0; i < cfg.Requests; i++ {
		jobs <- struct{}{}
	}
	close(jobs)

	results := make(chan int, cfg.Requests) // 0 means "no HTTP status" (request error)

	concurrency := cfg.Concurrency
	if concurrency > cfg.Requests {
		concurrency = cfg.Requests
	}

	var wg sync.WaitGroup
	wg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go func() {
			defer wg.Done()
			for range jobs {
				results <- doRequest(ctx, client, cfg.URL)
			}
		}()
	}

	start := time.Now()
	wg.Wait()
	duration := time.Since(start)
	close(results)

	report := Report{
		URL:         cfg.URL,
		Requests:    cfg.Requests,
		Concurrency: cfg.Concurrency,
		Duration:    duration,
		StatusCodes: make(map[int]int),
	}

	for status := range results {
		report.TotalDone++
		if status == 0 {
			report.Errors++
			continue
		}
		report.StatusCodes[status]++
	}

	return report, nil
}

// doRequest performs a single GET request and returns its status code, or
// 0 if the request could not be completed at all (network error, timeout,
// context cancellation, ...).
func doRequest(ctx context.Context, client *http.Client, url string) int {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	// Draining the body (instead of just closing it) lets the transport
	// reuse the connection for the next request instead of tearing it down.
	io.Copy(io.Discard, resp.Body)

	return resp.StatusCode
}
