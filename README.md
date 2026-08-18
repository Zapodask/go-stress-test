# Go Stress Test

A command line tool written in Go that runs load tests against web services. It sends a fixed total
number of HTTP requests to a target URL, spread across a configurable number of simultaneous calls,
and prints a report when the run finishes.

Built with the Go standard library only — no external dependencies.

## Parameters

| Flag | Required | Default | Description |
| --- | --- | --- | --- |
| `--url` | yes | — | URL of the service under test. Must use `http` or `https`. |
| `--requests` | no | `1` | Total number of requests to perform. |
| `--concurrency` | no | `1` | Number of simultaneous requests. |
| `--timeout` | no | `10s` | Per request timeout, e.g. `500ms`, `5s`, `1m`. |

Both `--flag=value` and `-flag value` forms are accepted. When `--concurrency` is greater than
`--requests`, it is reduced to `--requests`, since extra workers would have no work to do.

Invalid input prints the reason plus the usage text to stderr and exits with status `1`.

## Running with Docker

Build the image:

```bash
docker build -t go-stress-test .
```

Run the test:

```bash
docker run --rm go-stress-test --url=http://google.com --requests=1000 --concurrency=10
```

The build is multi-stage: a `golang:1.26-alpine` stage compiles a static binary, and the final image
is `scratch` plus the CA certificate bundle needed for HTTPS targets, resulting in an image of about
6 MB.

To test a service running on the host machine, use host networking so `localhost` resolves to the
host rather than to the container:

```bash
docker run --rm --network=host go-stress-test --url=http://localhost:8080 --requests=500 --concurrency=20
```

## Running from source

Requires Go 1.26 or newer.

```bash
go run . --url=http://google.com --requests=1000 --concurrency=10
```

Or build a local binary:

```bash
go build -o stress-test .
./stress-test --url=http://google.com --requests=1000 --concurrency=10
```

## Report

```
--------------------------------------------------
 LOAD TEST REPORT
--------------------------------------------------
 URL              : http://google.com
 Concurrency      : 10
 Total time       : 3.412s
 Total requests   : 1000
 Successful (200) : 987
--------------------------------------------------
 STATUS CODE DISTRIBUTION
   200 : 987
   404 : 8
   500 : 3
--------------------------------------------------
 Failed requests  : 2
--------------------------------------------------
```

- **Total time** — wall clock time of the whole run.
- **Total requests** — requests performed. Always equal to `--requests`.
- **Successful (200)** — responses with HTTP status 200.
- **Status code distribution** — every status code received, with its count, in ascending order.
- **Failed requests** — requests that never produced an HTTP status: DNS failures, refused
  connections and timeouts. These are counted separately because they have no status code.

## How it works

```
main.go
 └── internal/config   flag parsing and validation
 └── internal/runner   worker pool that performs the requests
 └── internal/report   aggregation and console rendering
```

The runner fills a buffered channel with exactly `--requests` jobs and closes it, then starts
`--concurrency` worker goroutines that consume from that channel until it is drained. Because the
total is defined by the number of jobs produced rather than by a timer or a rate, the exact request
count is guaranteed regardless of the concurrency level.

All workers share a single `http.Client` whose transport keeps up to `--concurrency` idle
connections per host, and every response body is drained and closed so connections are reused
instead of leaked.

## Tests

```bash
go test ./... -race
```

The suite covers flag validation and clamping, the exact request count across several
requests/concurrency combinations, the concurrency ceiling, status code aggregation, transport error
handling and the rendered report layout.
