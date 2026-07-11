# Concurrency Patterns in Go

A hands-on collection of **10 famous and practical concurrency patterns** implemented in Go, each with runnable code and its own documentation.

## Patterns

| # | Pattern | Package | Description |
|---|---------|---------|-------------|
| 1 | [Worker Pool](patterns/01-worker-pool/README.md) | `workerpool` | Fixed goroutines processing jobs from a shared queue |
| 2 | [Fan-In / Fan-Out](patterns/02-fan-in-fan-out/README.md) | `faninout` | Split work across workers, merge results into one stream |
| 3 | [Pipeline](patterns/03-pipeline/README.md) | `pipeline` | Chain processing stages connected by channels |
| 4 | [Producer-Consumer](patterns/04-producer-consumer/README.md) | `producerconsumer` | Decouple producers and consumers with a buffered channel |
| 5 | [Semaphore](patterns/05-semaphore/README.md) | `semaphore` | Limit concurrent access using a buffered channel |
| 6 | [Rate Limiter](patterns/06-rate-limiter/README.md) | `ratelimiter` | Control operation frequency with a token bucket |
| 7 | [Context Cancellation](patterns/07-context-cancellation/README.md) | `contextcancel` | Graceful shutdown and timeouts with `context.Context` |
| 8 | [ErrGroup](patterns/08-errgroup/README.md) | `errgroup` | Coordinate goroutines and propagate the first error |
| 9 | [Mutex & Shared State](patterns/09-mutex-shared-state/README.md) | `mutexstate` | Safely protect shared mutable data |
| 10 | [Select Multiplexing](patterns/10-select-multiplexing/README.md) | `selectmux` | Wait on multiple channels; first-ready wins |

## Quick Start

```bash
# Run a specific pattern demo
go run ./patterns/01-worker-pool/

# Run all pattern demos
go run ./cmd/demo/

# Run tests
go test ./...
```

## Requirements

- Go 1.22+

Each pattern lives in its own directory under `patterns/` with a `README.md` that explains the problem, the solution, trade-offs, and when to use it.
