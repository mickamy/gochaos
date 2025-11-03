# gochaos

A lightweight fault-injection library for Go. It brings chaos engineering principles to unit and integration tests safely and deterministically.

## Overview

gochaos allows you to inject reproducible random faults into your code to verify how it behaves under failure conditions.

You can simulate:

* transient errors
* timeouts or delays
* panics
* flaky external APIs

This helps validate retry logic, backoff behavior, and error recovery in a controlled environment.

## Installation

```bash
go get github.com/mickamy/gochaos
```

## Quick Example

```go
package main

import (
    "context"
    "fmt"
    "time"

    "github.com/mickamy/gochaos/chaos"
)

func main() {
    eng := chaos.New(
        chaos.WithSeed(42),          // deterministic randomness
        chaos.WithEnabled(true),     // enable manually or via GOCHAOS=1
    )

    // Define two rules: a timeout and a delay
    eng.Add(chaos.Rule().Tag("db").Probability(0.10).Action(chaos.Err(chaos.ErrTimeout)))
    eng.Add(chaos.Rule().Tag("db").Probability(0.05).Action(chaos.Sleep(300 * time.Millisecond)))

    ctx := context.Background()
    if err := eng.Maybe(ctx, "db"); err != nil {
        fmt.Println("chaos triggered:", err)
        return
    }

    fmt.Println("normal operation")
}
```

## Concepts

| Concept | Description                                                           |
| ------- | --------------------------------------------------------------------- |
| Engine  | Manages fault injection rules and randomness                          |
| Rule    | Associates a tag, probability, and action                             |
| Action  | Defines behavior to inject (sleep, error, panic)                      |
| Tag     | Logical name for grouping injection points (e.g. "db", "http-client") |

## HTTP Integrations

### HTTP Client

```go
cli := chaoshttp.Client(eng, "http-client")
resp, err := cli.Get("https://api.example.com")
```

### HTTP Server Middleware

```go
mux := http.NewServeMux()
mux.HandleFunc("/api", handler)

srv := &http.Server{
    Addr: ":8080",
    Handler: chaosserver.Middleware(eng, "api", mux),
}
srv.ListenAndServe()
```

When a fault is injected, the middleware returns `503 Service Unavailable`.

## Typical Use Cases

| Environment       | Purpose                               |
| ----------------- | ------------------------------------- |
| Unit tests        | Verify retry and recovery logic       |
| Integration tests | Simulate flaky APIs or slow responses |
| Local development | Tune timeout or retry parameters      |
| Staging           | Validate resilience before release    |

## Configuration

Enable fault injection explicitly:

```bash
export GOCHAOS=1
```

```go
eng := chaos.New(
    chaos.WithSeed(99),
    chaos.WithEnabled(os.Getenv("GOCHAOS") == "1"),
)
```

## Safety

* Disabled by default
* Deterministic with a fixed seed
* No network or system hooks; entirely in-process
* Safe for CI and local experiments, not intended for production

## License

[MIT](./LICENSE)
