package loadtest_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mthcavalcante/load-tester/internal/loadtest"
)

func TestRun_PerformsExactlyTheRequestedNumberOfRequests(t *testing.T) {
	var count int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&count, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	report, err := loadtest.Run(context.Background(), loadtest.Config{
		URL:         server.URL,
		Requests:    137, // deliberately not a multiple of the concurrency below
		Concurrency: 10,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := atomic.LoadInt64(&count); got != 137 {
		t.Fatalf("server received %d requests, want exactly 137", got)
	}
	if report.TotalDone != 137 {
		t.Fatalf("report.TotalDone = %d, want 137", report.TotalDone)
	}
	if report.StatusCodes[200] != 137 {
		t.Fatalf("report.StatusCodes[200] = %d, want 137", report.StatusCodes[200])
	}
}

func TestRun_NeverExceedsTheConfiguredConcurrency(t *testing.T) {
	var inFlight, maxInFlight int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cur := atomic.AddInt64(&inFlight, 1)
		for {
			max := atomic.LoadInt64(&maxInFlight)
			if cur <= max || atomic.CompareAndSwapInt64(&maxInFlight, max, cur) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		atomic.AddInt64(&inFlight, -1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	const concurrency = 5
	_, err := loadtest.Run(context.Background(), loadtest.Config{
		URL:         server.URL,
		Requests:    50,
		Concurrency: concurrency,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := atomic.LoadInt64(&maxInFlight); got > concurrency {
		t.Fatalf("observed %d concurrent requests, want at most %d", got, concurrency)
	}
}

func TestRun_TracksStatusCodeDistribution(t *testing.T) {
	var count int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt64(&count, 1)
		switch {
		case n <= 6:
			w.WriteHeader(http.StatusOK)
		case n <= 9:
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	report, err := loadtest.Run(context.Background(), loadtest.Config{
		URL:         server.URL,
		Requests:    10,
		Concurrency: 1, // deterministic ordering: requests are sequential
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if report.StatusCodes[200] != 6 {
		t.Fatalf("status 200 count = %d, want 6", report.StatusCodes[200])
	}
	if report.StatusCodes[404] != 3 {
		t.Fatalf("status 404 count = %d, want 3", report.StatusCodes[404])
	}
	if report.StatusCodes[500] != 1 {
		t.Fatalf("status 500 count = %d, want 1", report.StatusCodes[500])
	}
	if report.TotalDone != 10 {
		t.Fatalf("TotalDone = %d, want 10", report.TotalDone)
	}
}

func TestRun_CountsUnreachableURLAsErrorsNotStatusCodes(t *testing.T) {
	report, err := loadtest.Run(context.Background(), loadtest.Config{
		URL:         "http://127.0.0.1:1", // nothing listens here
		Requests:    5,
		Concurrency: 2,
		Timeout:     500 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if report.Errors != 5 {
		t.Fatalf("report.Errors = %d, want 5", report.Errors)
	}
	if report.TotalDone != 5 {
		t.Fatalf("report.TotalDone = %d, want 5", report.TotalDone)
	}
	if len(report.StatusCodes) != 0 {
		t.Fatalf("expected no status codes recorded, got %v", report.StatusCodes)
	}
}

func TestRun_ValidatesInput(t *testing.T) {
	cases := []loadtest.Config{
		{URL: "", Requests: 10, Concurrency: 1},
		{URL: "http://example.com", Requests: 0, Concurrency: 1},
		{URL: "http://example.com", Requests: 10, Concurrency: 0},
	}

	for _, cfg := range cases {
		if _, err := loadtest.Run(context.Background(), cfg); err == nil {
			t.Fatalf("expected an error for config %+v, got nil", cfg)
		}
	}
}
