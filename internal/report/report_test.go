package report

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"go-stress-test/internal/runner"
)

func TestBuildAggregatesResults(t *testing.T) {
	results := []runner.Result{
		{StatusCode: 200},
		{StatusCode: 200},
		{StatusCode: 404},
		{StatusCode: 500},
		{Err: errors.New("connection refused")},
	}

	report := Build("http://example.com", 4, 1500*time.Millisecond, results)

	if report.TotalRequests != 5 {
		t.Errorf("TotalRequests = %d, want 5", report.TotalRequests)
	}
	if report.StatusOK != 2 {
		t.Errorf("StatusOK = %d, want 2", report.StatusOK)
	}
	if report.Failed != 1 {
		t.Errorf("Failed = %d, want 1", report.Failed)
	}

	want := map[int]int{200: 2, 404: 1, 500: 1}
	if len(report.StatusCodes) != len(want) {
		t.Fatalf("StatusCodes = %v, want %v", report.StatusCodes, want)
	}
	for code, count := range want {
		if report.StatusCodes[code] != count {
			t.Errorf("StatusCodes[%d] = %d, want %d", code, report.StatusCodes[code], count)
		}
	}
}

func TestBuildIgnoresStatusOfFailedRequests(t *testing.T) {
	results := []runner.Result{{Err: errors.New("timeout")}, {Err: errors.New("timeout")}}

	report := Build("http://example.com", 2, time.Second, results)

	if len(report.StatusCodes) != 0 {
		t.Errorf("StatusCodes = %v, want empty", report.StatusCodes)
	}
	if report.Failed != 2 {
		t.Errorf("Failed = %d, want 2", report.Failed)
	}
}

func TestWriteRendersReport(t *testing.T) {
	results := []runner.Result{
		{StatusCode: 500},
		{StatusCode: 200},
		{StatusCode: 404},
		{StatusCode: 200},
		{Err: errors.New("timeout")},
	}

	var buf bytes.Buffer
	Build("http://example.com", 3, 2*time.Second, results).Write(&buf)
	output := buf.String()

	for _, line := range []string{
		" URL              : http://example.com",
		" Concurrency      : 3",
		" Total time       : 2s",
		" Total requests   : 5",
		" Successful (200) : 2",
		"   200 : 2",
		"   404 : 1",
		"   500 : 1",
		" Failed requests  : 1",
	} {
		if !strings.Contains(output, line) {
			t.Errorf("output missing %q\n%s", line, output)
		}
	}
}

func TestWriteSortsStatusCodesAscending(t *testing.T) {
	results := []runner.Result{{StatusCode: 503}, {StatusCode: 200}, {StatusCode: 301}}

	var buf bytes.Buffer
	Build("http://example.com", 1, time.Second, results).Write(&buf)
	output := buf.String()

	first := strings.Index(output, "   200 :")
	second := strings.Index(output, "   301 :")
	third := strings.Index(output, "   503 :")

	if first < 0 || second < 0 || third < 0 {
		t.Fatalf("missing status lines in output:\n%s", output)
	}
	if !(first < second && second < third) {
		t.Errorf("status codes not sorted ascending:\n%s", output)
	}
}

func TestWriteHandlesNoStatusCodes(t *testing.T) {
	var buf bytes.Buffer
	Build("http://example.com", 1, time.Second, []runner.Result{{Err: errors.New("dns")}}).Write(&buf)

	if !strings.Contains(buf.String(), "   none") {
		t.Errorf("expected a placeholder for the empty distribution:\n%s", buf.String())
	}
}
