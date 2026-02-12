# Concurrent Uptime Checker

A simple CLI tool written in Go that checks the availability of multiple websites concurrently using a worker-pool pattern.

This project demonstrates practical Go concurrency patterns such as goroutines, channels, WaitGroups, and controlled parallelism.

---

## What this tool does

Reads a list of URLs from a file and checks their availability concurrently.

For each URL, it reports:

- HTTP status code
- response duration
- error (if any)

Example output:

```
url=https://github.com status=200 duration=220ms err=<nil>
url=https://google.com status=200 duration=840ms err=<nil>
url=https://invalid-url-test.com status=0 duration=31ms err=dial tcp: lookup invalid-url-test.com: no such host
```

---

## Why this project exists

The goal of this project is to practice:

- worker pool design
- channel-based communication
- fan-out / fan-in concurrency pattern
- WaitGroup lifecycle management
- safe channel closing patterns
- HTTP client reuse with timeout
- CLI argument parsing
- file reading in Go

This is intended as a learning project and portfolio example...

---

## Project structure

```
cmd/uptime-checker
internal/checker
internal/worker
internal/reader
internal/model
urls.txt
```

---

## How it works

Pipeline architecture:

```
reader → jobs channel → worker pool → results channel → main
```

Flow:

1. URLs are read from a file
2. Jobs are sent to workers through a channel
3. Workers perform HTTP checks concurrently
4. Results are collected through another channel
5. Results are printed by the main process

Worker count is configurable.

---

## Running the project

Run with default values:

```
go run ./cmd/uptime-checker
```

Specify worker count:

```
go run ./cmd/uptime-checker -workers=2
```

Specify input file:

```
go run ./cmd/uptime-checker -input=urls.txt
```

Example:

```
go run ./cmd/uptime-checker -workers=4 -input=urls.txt
```

---

## urls.txt format

One URL per line:

```
https://google.com
https://github.com
https://stackoverflow.com
https://openai.com
```

Empty lines are ignored.

---

## Concurrency design

I used worker pool pattern in this project to avoid spawning an unbounded number of goroutines.

Key decisions:

- jobs channel distributes work
- results channel collects outputs
- WaitGroup tracks worker lifecycle
- only the orchestrator closes channels
- HTTP client is reused across workers
- request timeout prevents hanging goroutines

---

## Example worker pool lifecycle

```
start workers
send jobs
close jobs
wait workers
close results
collect results
```

---

## Future improvements (optional ideas)

- JSON output mode
- retries with backoff
- rate limiting
- context cancellation
- metrics reporting
- CSV export
- Dockerfile# Concurrent Uptime Checker

A simple CLI tool written in Go that checks the availability of multiple websites concurrently using a worker-pool pattern.

This project demonstrates practical Go concurrency patterns such as goroutines, channels, WaitGroups, and controlled parallelism.

---

## What this tool does

Reads a list of URLs from a file and checks their availability concurrently.

For each URL, it reports:

- HTTP status code
- response duration
- error (if any)

Example output:

```
url=https://github.com status=200 duration=220ms err=<nil>
url=https://google.com status=200 duration=840ms err=<nil>
url=https://invalid-url-test.com status=0 duration=31ms err=dial tcp: lookup invalid-url-test.com: no such host
```

---

## Why this project exists

The goal of this project is to practice and demonstrate:

- worker pool design
- channel-based communication
- fan-out / fan-in concurrency pattern
- WaitGroup lifecycle management
- safe channel closing patterns
- HTTP client reuse with timeout
- CLI argument parsing
- file reading in Go

This is intended as a learning project and portfolio example.

---

## Project structure

```
cmd/uptime-checker
internal/checker
internal/worker
internal/reader
internal/model
urls.txt
```

---

## How it works

Pipeline architecture:

```
reader → jobs channel → worker pool → results channel → main
```

Flow:

1. URLs are read from a file
2. Jobs are sent to workers through a channel
3. Workers perform HTTP checks concurrently
4. Results are collected through another channel
5. Results are printed by the main process

Worker count is configurable.

---

## Running the project

Run with default values:

```
go run ./cmd/uptime-checker
```

Specify worker count:

```
go run ./cmd/uptime-checker -workers=2
```

Specify input file:

```
go run ./cmd/uptime-checker -input=urls.txt
```

Example:

```
go run ./cmd/uptime-checker -workers=4 -input=urls.txt
```

---

## urls.txt format

One URL per line:

```
https://google.com
https://github.com
https://stackoverflow.com
https://openai.com
```

Empty lines are ignored.

---

## Concurrency design

This project uses a worker pool pattern to avoid spawning an unbounded number of goroutines.

Key decisions:

- jobs channel distributes work
- results channel collects outputs
- WaitGroup tracks worker lifecycle
- only the orchestrator closes channels
- HTTP client is reused across workers
- request timeout prevents hanging goroutines

---

## Example worker pool lifecycle

```
start workers
send jobs
close jobs
wait workers
close results
collect results
```

---

## Future improvements (optional ideas)

- JSON output mode
- retries with backoff
- rate limiting
- context cancellation
- metrics reporting
- CSV export
- Dockerfile
