package config

import (
	"testing"
	"time"
)

func TestParseValidArguments(t *testing.T) {
	cfg, err := Parse([]string{"--url=http://example.com", "--requests=1000", "--concurrency=10"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.URL != "http://example.com" {
		t.Errorf("URL = %q, want %q", cfg.URL, "http://example.com")
	}
	if cfg.Requests != 1000 {
		t.Errorf("Requests = %d, want 1000", cfg.Requests)
	}
	if cfg.Concurrency != 10 {
		t.Errorf("Concurrency = %d, want 10", cfg.Concurrency)
	}
	if cfg.Timeout != 10*time.Second {
		t.Errorf("Timeout = %s, want 10s", cfg.Timeout)
	}
}

func TestParseSingleDashForm(t *testing.T) {
	cfg, err := Parse([]string{"-url", "https://example.com", "-requests", "5", "-concurrency", "2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.URL != "https://example.com" || cfg.Requests != 5 || cfg.Concurrency != 2 {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

func TestParseCustomTimeout(t *testing.T) {
	cfg, err := Parse([]string{"--url=http://example.com", "--timeout=250ms"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Timeout != 250*time.Millisecond {
		t.Errorf("Timeout = %s, want 250ms", cfg.Timeout)
	}
}

func TestParseClampsConcurrencyToRequests(t *testing.T) {
	cfg, err := Parse([]string{"--url=http://example.com", "--requests=3", "--concurrency=50"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Concurrency != 3 {
		t.Errorf("Concurrency = %d, want 3", cfg.Concurrency)
	}
}

func TestParseInvalidArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"missing url", []string{"--requests=10", "--concurrency=2"}},
		{"empty url", []string{"--url=", "--requests=10"}},
		{"missing scheme", []string{"--url=example.com"}},
		{"unsupported scheme", []string{"--url=ftp://example.com"}},
		{"missing host", []string{"--url=http://"}},
		{"zero requests", []string{"--url=http://example.com", "--requests=0"}},
		{"negative requests", []string{"--url=http://example.com", "--requests=-5"}},
		{"zero concurrency", []string{"--url=http://example.com", "--concurrency=0"}},
		{"negative concurrency", []string{"--url=http://example.com", "--concurrency=-1"}},
		{"zero timeout", []string{"--url=http://example.com", "--timeout=0s"}},
		{"unknown flag", []string{"--url=http://example.com", "--rate=10"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Parse(tt.args); err == nil {
				t.Fatalf("expected an error for args %v", tt.args)
			}
		})
	}
}
