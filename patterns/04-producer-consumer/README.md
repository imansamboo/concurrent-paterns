# Producer-Consumer

## Overview

The **Producer-Consumer** pattern decouples components that **produce** data from those that **consume** it, using a shared channel as a buffer. Producers and consumers run at independent rates without blocking each other (within buffer limits).

## Problem It Solves

- Tight coupling between data generation and processing
- **Speed mismatch** — producers burst while consumers process slowly (or vice versa)
- Need for a simple, idiomatic queue between concurrent components

## How It Works

```
producer 1 ──┐
             ├──► [ buffered channel ] ──► consumer 1
producer 2 ──┘                           consumer 2
                                         consumer 3
```

1. **Producers** send items to a shared channel.
2. **Consumers** read until the channel is closed.
3. A **buffer** absorbs temporary rate differences.
4. A coordinator **closes the channel** after all producers finish, signaling consumers to stop.

## Implementation Highlights

```go
items := make(chan string, bufferSize)

// Producers
go func() {
    prodWG.Wait()
    close(items)  // no more items — consumers exit their range loop
}()

// Consumers
for item := range items {
    process(item)
}
```

Closing the channel is the idiomatic "poison pill" in Go — no sentinel values needed.

## When to Use

- Log ingestion (writers produce, processors consume)
- Task queues between services or goroutines
- Any system where creation and consumption lifecycles differ

## Trade-offs

| Pros | Cons |
|------|------|
| Simple and idiomatic in Go | Unbounded buffer can hide backpressure problems |
| Natural load leveling with buffer | Multiple producers require sync before close |
| Multiple consumers share work automatically | No priority or replay without extra design |

## Buffer Sizing

- **Unbuffered (`make(chan T)`)** — synchronous handoff; producer blocks until consumer reads.
- **Buffered (`make(chan T, n)`)** — producer can send up to *n* items without blocking.

Choose buffer size based on burst tolerance and memory budget.

## Run the Demo

```bash
go run ./patterns/04-producer-consumer/
```

Two producers each send 5 items; three consumers process them concurrently.

## Related Patterns

- **Worker Pool** — consumers are often a fixed pool of workers
- **Pipeline** — each stage acts as consumer of upstream and producer for downstream
- **Rate Limiter** — can throttle producers before they flood the channel
