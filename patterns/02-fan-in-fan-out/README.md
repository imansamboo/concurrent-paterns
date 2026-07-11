# Fan-In / Fan-Out

## Overview

**Fan-Out** splits a single stream of work across multiple goroutines so they process items in parallel. **Fan-In** merges multiple output channels back into one stream. Together they form one of the most common patterns in Go concurrent pipelines.

## Problem It Solves

- A single goroutine cannot keep up with incoming work
- You need **horizontal scaling** of CPU-bound or I/O-bound processing
- Multiple upstream sources must be **combined** into one downstream consumer

## How It Works

```
         fan-out                    fan-in
              ┌── worker 1 ──► ch1 ──┐
input ch ─────┼── worker 2 ──► ch2 ──┼──► merged ch
              └── worker 3 ──► ch3 ──┘
```

### Fan-Out

Each worker reads from the **same** input channel. Go's channel semantics guarantee each value is delivered to exactly one receiver, so work is distributed automatically without explicit assignment.

### Fan-In

A merger goroutine per input channel forwards values to a shared output channel. A `WaitGroup` closes the output only after all inputs are drained.

## Implementation Highlights

```go
// Fan-out: N goroutines share one input channel
for i := 0; i < workers; i++ {
    go func(out chan R) {
        for v := range inputs {
            out <- fn(v)
        }
        close(out)
    }(out)
}

// Fan-in: merge with WaitGroup
for _, ch := range inputs {
    go func(c <-chan T) {
        for v := range c { out <- v }
        wg.Done()
    }(ch)
}
```

Generics (`FanOut[T, R]`, `FanIn[T]`) make the pattern reusable for any type.

## When to Use

- Parallel map operations over a stream (parse, transform, enrich)
- Aggregating results from multiple API calls or shard readers
- Building scalable data processing pipelines

## Trade-offs

| Pros | Cons |
|------|------|
| Linear speedup up to worker count | Fan-in order is non-deterministic |
| Composable with pipelines | Each fan-out worker needs its own output channel |
| No central coordinator needed | Harder to cancel mid-flight without context |

## Run the Demo

```bash
go run ./patterns/02-fan-in-fan-out/
```

Prints squares of 1–12 in arbitrary order (fan-in does not preserve input order).

## Related Patterns

- **Worker Pool** — fan-out with a fixed pool abstraction and job queue
- **Pipeline** — fan-out/fan-in often appear as stages inside a pipeline
- **Select Multiplexing** — alternative fan-in using `select` on multiple channels
