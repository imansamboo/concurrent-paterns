# Worker Pool

## Overview

The **Worker Pool** pattern maintains a fixed number of goroutines ("workers") that pull jobs from a shared channel and process them concurrently. Instead of spawning one goroutine per task—which can overwhelm the scheduler when task count is huge—you cap parallelism at a known, tunable limit.

## Problem It Solves

- **Unbounded goroutine creation** when handling thousands of requests or tasks
- **Resource exhaustion** (memory, file descriptors, DB connections)
- Need for **predictable throughput** and backpressure via channel buffering

## How It Works

```
                    ┌─────────┐
  jobs ────────────►│ job ch  │────► worker 1 ──┐
                    │         │────► worker 2 ──┼──► results
                    │ (queue) │────► worker 3 ──┘
                    └─────────┘
```

1. A **job channel** feeds work items to the pool.
2. **N worker goroutines** read from the channel in a loop.
3. Each worker processes a job and sends a **result** to an output channel.
4. A **WaitGroup** ensures the result channel closes only after all workers exit.
5. **Context cancellation** lets workers stop early on shutdown or timeout.

## Implementation Highlights

```go
for i := 0; i < p.workers; i++ {
    go func() {
        defer wg.Done()
        for job := range jobsCh {
            results <- process(job)
        }
    }()
}
```

Workers exit when `jobsCh` is closed and drained. The result channel is closed in a separate goroutine after `wg.Wait()`.

## When to Use

- HTTP servers handling background tasks (image resize, email send)
- Batch processing pipelines with a known concurrency ceiling
- Any workload where task count ≫ desired parallelism

## Trade-offs

| Pros | Cons |
|------|------|
| Bounded resource usage | Pool size must be tuned for workload |
| Simple mental model | Idle workers consume minimal but non-zero memory |
| Natural backpressure with buffered job channel | Shutting down mid-job requires context handling |

## Run the Demo

```bash
go run ./patterns/01-worker-pool/
```

Expected output: 10 lines showing which worker processed each job.

## Related Patterns

- **Fan-Out** — multiple workers without a formal pool abstraction
- **Semaphore** — limits concurrency without a dedicated job queue
- **Pipeline** — chains stages; each stage can internally use a worker pool
