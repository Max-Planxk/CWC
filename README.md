![CWC — Concurrent Website Checker](assets/banner.png)
# CWC — Concurrent Website Checker

A lightweight command-line website availability checker built in Go. It uses goroutines, channels and a bounded worker pool to check multiple HTTP endpoints concurrently without spawning unlimited requests.

## Features

- Interactive terminal menu and scriptable CLI
- URL arguments and text-file input
- Configurable concurrency and HTTP timeouts
- HTTP status, request latency and failure classification
- Batch summary and meaningful exit codes
- Standard-library-only implementation
- Automated tests, race detection and controlled benchmarks

## Installation

```sh
git clone https://github.com/Max-Planxk/CWC.git
cd CWC
go build -o cwc .
./cwc
```

Go is required to build the executable. Run `./cwc.exe` on Windows after building with `go build -o cwc.exe .`.

## Usage

```sh
./cwc
./cwc -workers=3 -timeout=5s https://example.com https://go.dev
./cwc -file=urls.txt -workers=5
```

The interactive menu opens when no arguments are provided. Exit codes in argument mode: 0 = all healthy, 1 = at least one check failed, 2 = invalid input.

## CLI Demo

![CWC interactive mode and concurrent website check](assets/fAHHH.png)

## Architecture

```text
CLI / Interactive menu / URL file
               |
          Jobs channel
               |
       Bounded worker pool
               |
         Results channel
               |
          Batch summary
```

- `main.go`: CLI entry point and batch summary
- `interactive.go`: interactive input and menu
- `input.go`: URL-file parsing
- `checker.go`: HTTP requests and structured results
- `worker.go`: worker pool and channel coordination
- `*_test.go`: automated tests and benchmarks

## Performance

Measured on Fedora Linux, AMD Ryzen 7 7445HS, using three local HTTP routes with a controlled 250 ms delay each.

| Mode | Time per batch |
|---|---:|
| 1 worker | 752.900 ms |
| 3 workers | 251.564 ms |

Approximately **2.99x faster** for this controlled I/O-bound workload. The four automated tests and race-detector run passed locally. Real network timings vary.

## Testing

```sh
go test -v ./...
go test -race ./...
go test -run '^$' -bench BenchmarkRunChecks -benchtime=3x
```

## Limitations

HTTP 2xx responses are classified as healthy; non-2xx responses are HTTP errors, not necessarily downtime. Timings measure response-header latency. This tool performs one-shot checks, not continuous monitoring. Use responsible concurrency limits and check only endpoints you are authorized to access.