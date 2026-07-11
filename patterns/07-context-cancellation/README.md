# Context Cancellation

## Overview

**Context cancellation** is Go's standard mechanism for propagating **deadlines, timeouts, and manual cancel signals** across goroutine trees. Every long-running or blocking operation should accept a `context.Context` and exit promptly when it is cancelled.

## Problem It Solves

- Goroutines that leak after a request completes or times out
- Cascading shutdown — one cancel should stop an entire subtree of work
- Uniform API for timeout vs manual cancel vs deadline

## How It Works

```
context.Background()
       │
       ▼
WithTimeout(300ms) ──► parent ctx
       │
       ├──► goroutine 1 (checks ctx.Done())
       └──► goroutine 2 (checks ctx.Done())
```

When the context is cancelled or times out:

1. `ctx.Done()` closes (a `<-chan struct{}`)
2. `ctx.Err()` returns `context.Canceled` or `context.DeadlineExceeded`
3. All descendants inherit the cancellation

## Implementation Highlights

Always combine blocking operations with context in a `select`:

```go
select {
case <-time.After(duration):
    return nil
case <-ctx.Done():
    return ctx.Err()
}
```

For loops and channel receives:

```go
for {
    select {
    case <-ctx.Done():
        return ctx.Err()
    case item := <-items:
        process(item)
    }
}
```

## Context Types

| Constructor | Use Case |
|-------------|----------|
| `context.WithCancel` | Manual stop (user abort, shutdown signal) |
| `context.WithTimeout` | Relative timeout (`5 * time.Second`) |
| `context.WithDeadline` | Absolute wall-clock deadline |
| `context.WithValue` | Request-scoped metadata (use sparingly) |

## When to Use

- HTTP handlers (request context cancels when client disconnects)
- gRPC and database calls with timeouts
- Any goroutine spawned for a bounded operation

## Trade-offs

| Pros | Cons |
|------|------|
| Idiomatic, built into stdlib | Requires discipline — easy to forget ctx checks |
| Propagates automatically to children | `WithValue` can become implicit global state |
| Composable (deadline + cancel) | Does not stop work unless you check `Done()` |

## Rules of Thumb

1. Pass `context` as the **first parameter**.
2. Never store context in a struct — pass it per call.
3. Only the **creator** of a derived context should call `cancel()`.
4. Always `defer cancel()` after `WithCancel` / `WithTimeout` / `WithDeadline`.

## Run the Demo

```bash
go run ./patterns/07-context-cancellation/
```

Shows timeout, manual cancel, deadline, and parent-to-child propagation.

## Related Patterns

- **Worker Pool** — workers should exit on context cancel
- **Pipeline** — pass context through every stage
- **ErrGroup** — often combined with context for coordinated shutdown
