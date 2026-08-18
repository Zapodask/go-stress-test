package runner

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"go-stress-test/internal/config"
)

func TestRunPerformsExactRequestCount(t *testing.T) {
	tests := []struct {
		requests    int
		concurrency int
	}{
		{1, 1},
		{10, 1},
		{100, 10},
		{97, 8},
		{5, 5},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d_requests_%d_concurrency", tt.requests, tt.concurrency), func(t *testing.T) {
			var hits int64
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt64(&hits, 1)
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()

			results := Run(newConfig(server.URL, tt.requests, tt.concurrency))

			if got := int(atomic.LoadInt64(&hits)); got != tt.requests {
				t.Errorf("server received %d requests, want %d", got, tt.requests)
			}
			if len(results) != tt.requests {
				t.Errorf("len(results) = %d, want %d", len(results), tt.requests)
			}
		})
	}
}

func TestRunRespectsConcurrencyLimit(t *testing.T) {
	const concurrency = 5

	var inFlight, maxInFlight int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current := atomic.AddInt64(&inFlight, 1)
		for {
			observed := atomic.LoadInt64(&maxInFlight)
			if current <= observed || atomic.CompareAndSwapInt64(&maxInFlight, observed, current) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		atomic.AddInt64(&inFlight, -1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	Run(newConfig(server.URL, 50, concurrency))

	if got := atomic.LoadInt64(&maxInFlight); got > concurrency {
		t.Errorf("max in-flight requests = %d, want at most %d", got, concurrency)
	}
}

func TestRunReportsStatusCodes(t *testing.T) {
	var served int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch atomic.AddInt64(&served, 1) % 3 {
		case 0:
			w.WriteHeader(http.StatusNotFound)
		case 1:
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	results := Run(newConfig(server.URL, 30, 3))

	counts := make(map[int]int)
	for _, result := range results {
		if result.Err != nil {
			t.Fatalf("unexpected error: %v", result.Err)
		}
		counts[result.StatusCode]++
	}

	for _, code := range []int{http.StatusOK, http.StatusNotFound, http.StatusInternalServerError} {
		if counts[code] != 10 {
			t.Errorf("status %d counted %d times, want 10", code, counts[code])
		}
	}
}

func TestRunReportsTransportErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := server.URL
	server.Close()

	results := Run(newConfig(url, 5, 2))

	if len(results) != 5 {
		t.Fatalf("len(results) = %d, want 5", len(results))
	}

	for _, result := range results {
		if result.Err == nil {
			t.Errorf("expected a transport error, got status %d", result.StatusCode)
		}
		if result.StatusCode != 0 {
			t.Errorf("StatusCode = %d, want 0", result.StatusCode)
		}
	}
}

func newConfig(url string, requests, concurrency int) config.Config {
	return config.Config{
		URL:         url,
		Requests:    requests,
		Concurrency: concurrency,
		Timeout:     5 * time.Second,
	}
}
