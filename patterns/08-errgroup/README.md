# ErrGroup

## Overview

**ErrGroup** coordinates a group of goroutines and captures the **first error** returned by any of them. An extended variant ties into `context.Context` so that one failure **cancels sibling goroutines**, enabling fast, coordinated shutdown.

## Problem It Solves

- Manually tracking errors from many goroutines with shared variables and mutexes
- Deciding what to do when one parallel task fails (cancel the rest)
- Boilerplate `WaitGroup` + error channel plumbing

## How It Works

```
        ┌── task 1 ──► ok
Group ──┼── task 2 ──► error ──► stored, optionally cancel ctx
        └── task 3 ──► cancelled / ok
                    │
                    ▼
                 Wait() → first error
```

Each `Go()` launches a goroutine. On first error:

- **Basic group** — error is saved; siblings continue unless they check context
- **Context group** — `cancel()` is called; siblings should observe `ctx.Done()`

## Implementation Highlights

```go
func (g *Group) Go(fn func() error) {
    g.wg.Add(1)
    go func() {
        defer g.wg.Done()
        if err := fn(); err != nil {
            g.errOnce.Do(func() { g.err = err })
        }
    }()
}
```

`sync.Once` ensures only the first error is recorded.

## Production Library

Go's extended library provides this officially:

```go
import "golang.org/x/sync/errgroup"

g, ctx := errgroup.WithContext(context.Background())
g.Go(func() error { ... })
if err := g.Wait(); err != nil { ... }
```

This demo reimplements the core behavior without external dependencies.

## When to Use

- Parallel HTTP fetches where one 500 should abort the batch
- Fan-out shard queries to a database
- Startup/shutdown of multiple subsystems

## Trade-offs

| Pros | Cons |
|------|------|
| Clean error propagation | Only first error is kept (others are lost) |
| Context variant enables fast cancel | Siblings must cooperatively check context |
| Replaces error channel + WaitGroup boilerplate | Not suitable when you need all errors collected |

## ErrGroup vs WaitGroup

| WaitGroup | ErrGroup |
|-----------|----------|
| Waits for completion only | Waits + returns first error |
| No built-in cancel | Context variant cancels siblings |

## Run the Demo

```bash
go run ./patterns/08-errgroup/
```

## Related Patterns

- **Context Cancellation** — almost always paired with context-aware ErrGroup
- **Fan-In / Fan-Out** — errgroup coordinates parallel fan-out tasks
- **Worker Pool** — pool shutdown on first fatal error
