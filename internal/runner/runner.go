package runner

import (
	"io"
	"net/http"
	"sync"

	"go-stress-test/internal/config"
)

type Result struct {
	StatusCode int
	Err        error
}

func Run(cfg config.Config) []Result {
	client := newClient(cfg)

	jobs := make(chan struct{}, cfg.Requests)
	results := make(chan Result, cfg.Requests)

	var wg sync.WaitGroup
	for i := 0; i < cfg.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				results <- do(client, cfg.URL)
			}
		}()
	}

	for i := 0; i < cfg.Requests; i++ {
		jobs <- struct{}{}
	}
	close(jobs)

	wg.Wait()
	close(results)

	collected := make([]Result, 0, cfg.Requests)
	for result := range results {
		collected = append(collected, result)
	}

	return collected
}

func newClient(cfg config.Config) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = cfg.Concurrency
	transport.MaxIdleConnsPerHost = cfg.Concurrency

	return &http.Client{
		Timeout:   cfg.Timeout,
		Transport: transport,
	}
}

func do(client *http.Client, target string) Result {
	resp, err := client.Get(target)
	if err != nil {
		return Result{Err: err}
	}
	defer resp.Body.Close()

	io.Copy(io.Discard, resp.Body)

	return Result{StatusCode: resp.StatusCode}
}
