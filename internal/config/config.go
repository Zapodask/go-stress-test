package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"time"
)

type Config struct {
	URL         string
	Requests    int
	Concurrency int
	Timeout     time.Duration
}

func Parse(args []string) (Config, error) {
	fs := flag.NewFlagSet("stress-test", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var cfg Config
	fs.StringVar(&cfg.URL, "url", "", "target service URL")
	fs.IntVar(&cfg.Requests, "requests", 1, "total number of requests")
	fs.IntVar(&cfg.Concurrency, "concurrency", 1, "number of simultaneous requests")
	fs.DurationVar(&cfg.Timeout, "timeout", 10*time.Second, "per request timeout")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}

	if cfg.Concurrency > cfg.Requests {
		cfg.Concurrency = cfg.Requests
	}

	return cfg, nil
}

func (c Config) validate() error {
	if c.URL == "" {
		return errors.New("--url is required")
	}

	parsed, err := url.Parse(c.URL)
	if err != nil {
		return fmt.Errorf("--url is not a valid URL: %w", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("--url must use http or https, got %q", parsed.Scheme)
	}

	if parsed.Host == "" {
		return errors.New("--url must contain a host")
	}

	if c.Requests < 1 {
		return fmt.Errorf("--requests must be at least 1, got %d", c.Requests)
	}

	if c.Concurrency < 1 {
		return fmt.Errorf("--concurrency must be at least 1, got %d", c.Concurrency)
	}

	if c.Timeout <= 0 {
		return fmt.Errorf("--timeout must be greater than zero, got %s", c.Timeout)
	}

	return nil
}

func Usage() string {
	return `Usage: stress-test --url=<url> --requests=<n> --concurrency=<n> [--timeout=<duration>]

  --url          target service URL (required, http or https)
  --requests     total number of requests (default 1)
  --concurrency  number of simultaneous requests (default 1)
  --timeout      per request timeout (default 10s)
`
}
