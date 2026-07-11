# Select Multiplexing

## Overview

Go's **`select`** statement lets one goroutine **wait on multiple channel operations** simultaneously. The first case that is ready executes. This enables patterns like racing services, timeouts, graceful cancellation, and non-blocking checks.

## Problem It Solves

- Waiting on work from several sources without busy-polling
- Implementing **timeouts** without separate timer goroutines per operation
- **Cancelling blocked receives** when shutdown is requested
- **Non-blocking** channel operations with the `default` case

## How It Works

```go
select {
case msg := <-chA:
    handleA(msg)
case msg := <-chB:
    handleB(msg)
case <-ctx.Done():
    return ctx.Err()
case <-time.After(timeout):
    return errTimeout
default:
    // none ready — fall through immediately
}
```

Go pseudo-randomly chooses among multiple ready cases to prevent starvation.

## Patterns in This Demo

### 1. First Response Wins

Query multiple backends in parallel; take the fastest reply:

```go
select {
case result := <-fast:
    use(result)
case result := <-slow:
    use(result)
}
```

### 2. Timeout

Bound how long you wait for an operation:

```go
select {
case v := <-work:
    return v
case <-time.After(100 * time.Millisecond):
    return errTimeout
}
```

Prefer `context.WithTimeout` in production code over raw `time.After` in loops (timer allocation).

### 3. OrDone

Wrap a channel so it also respects a cancel signal:

```go
select {
case v, ok := <-c:
    ...
case <-done:
    return
}
```

Used heavily in pipeline teardown — stop reading from upstream when downstream cancels.

### 4. Default Case (Non-blocking)

```go
select {
case v := <-ch:
    process(v)
default:
    // channel empty — do something else
}
```

## When to Use

| Pattern | Use Case |
|---------|----------|
| Multi-source merge | Aggregating events from several channels |
| Timeout | Network calls, user-facing latency SLAs |
| OrDone | Pipeline cancellation |
| Default | Try-receive / try-send without blocking |

## Trade-offs

| Pros | Cons |
|------|------|
| Expressive, built into language | `select` with many cases is hard to read |
| No polling loops needed | Non-deterministic when multiple cases ready |
| Composes with context | `time.After` in hot loops allocates timers |

## Run the Demo

```bash
go run ./patterns/10-select-multiplexing/
```

Demonstrates race, timeout, OrDone cancellation, and non-blocking select.

## Related Patterns

- **Context Cancellation** — `ctx.Done()` is the standard select case for cancel
- **Fan-In** — alternative to select for merging many channels
- **Pipeline** — OrDone wraps stages for clean shutdown
