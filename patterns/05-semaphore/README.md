# Semaphore

## Overview

A **Semaphore** limits how many goroutines can access a resource or run a section of code **at the same time**. In Go, the idiomatic implementation uses a **buffered channel** whose capacity equals the maximum concurrency.

## Problem It Solves

- Too many concurrent DB queries, HTTP requests, or file opens
- Protecting external services from overload
- Implementing **bounded parallelism** without a full worker pool

## How It Works

```
tokens channel (buffer = 3): [ ● ● ● ]

Acquire:  send struct{}{}  → takes a token (blocks if full)
Release:  receive          → returns a token
```

Think of the buffered channel as a bucket of permits:

- Empty slots = available permits
- Sending on acquire fills a slot (blocks when buffer is full)
- Receiving on release frees a slot

## Implementation Highlights

```go
type Semaphore struct {
    tokens chan struct{}
}

func NewSemaphore(n int) *Semaphore {
    return &Semaphore{tokens: make(chan struct{}, n)}
}

func (s *Semaphore) Acquire() { s.tokens <- struct{}{} }
func (s *Semaphore) Release() { <-s.tokens }
```

Using `struct{}` avoids allocations — it is a zero-size type.

## When to Use

- Limit concurrent API calls to a third-party service
- Cap parallel disk or network I/O
- Any "at most N at once" requirement

## Trade-offs

| Pros | Cons |
|------|------|
| Minimal code, no external deps | No fairness guarantee (Go scheduler decides who acquires next) |
| Composable with `defer Release()` | Deadlock if Acquire without matching Release |
| Works across unrelated goroutines | Does not queue work — only gates entry |

## Semaphore vs Worker Pool

| Semaphore | Worker Pool |
|-----------|-------------|
| Goroutines create themselves, gate on entry | Fixed workers pull from a job queue |
| Good when tasks are already spawned | Good when tasks arrive as a stream |

## Run the Demo

```bash
go run ./patterns/05-semaphore/
```

Launches 10 tasks but never more than 3 run concurrently.

## Related Patterns

- **Worker Pool** — alternative when you want reusable workers
- **Rate Limiter** — limits *rate* over time, not just concurrent count
- **Mutex** — semaphore of 1 is equivalent to a mutex for entry counting
