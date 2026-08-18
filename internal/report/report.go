package report

import (
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"

	"go-stress-test/internal/runner"
)

const separator = "--------------------------------------------------"

type Report struct {
	URL           string
	Concurrency   int
	TotalDuration time.Duration
	TotalRequests int
	StatusOK      int
	StatusCodes   map[int]int
	Failed        int
}

func Build(url string, concurrency int, duration time.Duration, results []runner.Result) Report {
	report := Report{
		URL:           url,
		Concurrency:   concurrency,
		TotalDuration: duration,
		TotalRequests: len(results),
		StatusCodes:   make(map[int]int),
	}

	for _, result := range results {
		if result.Err != nil {
			report.Failed++
			continue
		}

		report.StatusCodes[result.StatusCode]++
		if result.StatusCode == http.StatusOK {
			report.StatusOK++
		}
	}

	return report
}

func (r Report) Write(w io.Writer) {
	fmt.Fprintln(w, separator)
	fmt.Fprintln(w, " LOAD TEST REPORT")
	fmt.Fprintln(w, separator)
	fmt.Fprintf(w, " URL              : %s\n", r.URL)
	fmt.Fprintf(w, " Concurrency      : %d\n", r.Concurrency)
	fmt.Fprintf(w, " Total time       : %s\n", r.TotalDuration.Round(time.Millisecond))
	fmt.Fprintf(w, " Total requests   : %d\n", r.TotalRequests)
	fmt.Fprintf(w, " Successful (200) : %d\n", r.StatusOK)
	fmt.Fprintln(w, separator)
	fmt.Fprintln(w, " STATUS CODE DISTRIBUTION")

	if len(r.StatusCodes) == 0 {
		fmt.Fprintln(w, "   none")
	}

	for _, code := range r.sortedCodes() {
		fmt.Fprintf(w, "   %d : %d\n", code, r.StatusCodes[code])
	}

	fmt.Fprintln(w, separator)
	fmt.Fprintf(w, " Failed requests  : %d\n", r.Failed)
	fmt.Fprintln(w, separator)
}

func (r Report) sortedCodes() []int {
	codes := make([]int, 0, len(r.StatusCodes))
	for code := range r.StatusCodes {
		codes = append(codes, code)
	}
	sort.Ints(codes)

	return codes
}
