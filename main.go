package main

import (
	"fmt"
	"os"
	"time"

	"go-stress-test/internal/config"
	"go-stress-test/internal/report"
	"go-stress-test/internal/runner"
)

func main() {
	cfg, err := config.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n\n%s", err, config.Usage())
		os.Exit(1)
	}

	start := time.Now()
	results := runner.Run(cfg)
	elapsed := time.Since(start)

	report.Build(cfg.URL, cfg.Concurrency, elapsed, results).Write(os.Stdout)
}
