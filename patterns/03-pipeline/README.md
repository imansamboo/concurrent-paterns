# Pipeline

## Overview

The **Pipeline** pattern chains stages of processing, where each stage is a goroutine that reads from an input channel, transforms data, and writes to an output channel. Stages run **concurrently**, and data flows through the pipe as it becomes available.

## Problem It Solves

- Monolithic processing loops that are hard to test and reuse
- Need for **streaming** processing (handle items as they arrive, not all at once)
- Composing independent transformation steps with clear boundaries

## How It Works

```
Generate ──► Square ──► FilterEven ──► consumer
  (stage1)   (stage2)    (stage3)
```

Each stage follows the same contract:

1. Receive values from `<-chan T`
2. Transform or filter
3. Send results to a new `<-chan U`
4. Close the output channel when input is exhausted

Because stages run in parallel, while stage 2 squares value *n*, stage 1 may already be generating *n+1*.

## Implementation Highlights

```go
func Square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            out <- n * n
        }
    }()
    return out
}
```

The `defer close(out)` idiom is critical: closing propagates the "done" signal downstream so the entire pipeline unwinds cleanly.

## When to Use

- ETL and log processing streams
- Image/video frame processing chains
- Any multi-step transformation where stages are independently useful

## Trade-offs

| Pros | Cons |
|------|------|
| Stages are testable in isolation | Unbuffered channels can serialize stages |
| Natural backpressure | Error handling across stages needs explicit design |
| Memory-efficient streaming | Many stages = many goroutines |

## Tips

- Add **buffered channels** between slow stages to decouple throughput.
- Pass **`context.Context`** into stages for cancellation.
- Use a **done channel** or context to abort the pipeline on first error.

## Run the Demo

```bash
go run ./patterns/03-pipeline/
```

Prints even squares: 4, 16, 36, 64, 100 (from 1²..10²).

## Related Patterns

- **Fan-In / Fan-Out** — pipeline stages often fan out internally
- **Worker Pool** — a stage can use a pool instead of one goroutine
- **Producer-Consumer** — each pipeline stage is a producer for the next consumer
