# Rate Limiter

## Overview

A **Rate Limiter** controls how frequently operations are allowed to occur over time. Unlike a semaphore (which caps simultaneous execution), a rate limiter caps **throughput** — e.g., "at most 100 requests per second."

## Problem It Solves

- Hitting API rate limits on external services
- Protecting your own service from abuse or accidental floods
- Smoothing traffic spikes while allowing controlled bursts

## How It Works

This implementation uses a **Token Bucket** algorithm:

```
         refill ticker (every 1/rate sec)
              │
              ▼
        ┌─────────────┐
        │ token bucket │──► Wait() blocks until token available
        │  (buffered   │
        │   channel)   │
        └─────────────┘
```

1. Bucket holds up to `burst` tokens.
2. A background goroutine adds tokens at a fixed interval.
3. Each operation calls `Wait()` to consume one token.
4. If the bucket is empty, the caller blocks until refill.

## Implementation Highlights

```go
func (tb *TokenBucket) refill() {
    ticker := time.NewTicker(tb.rate)
    for range ticker.C {
        select {
        case tb.tokens <- struct{}{}:
        default: // bucket already full — drop token
        }
    }
}
```

The non-blocking send on refill prevents tokens from accumulating beyond burst size.

## When to Use

- Client-side throttling for REST/gRPC APIs
- Database write batching
- Login attempt throttling

## Trade-offs

| Pros | Cons |
|------|------|
| Allows bursts (better UX than strict spacing) | Token bucket is approximate under heavy load |
| Simple channel-based implementation | Distributed rate limiting needs Redis/etc. |
| Easy to reason about | Fixed rate may not adapt to server feedback (429 responses) |

## Alternatives

| Algorithm | Behavior |
|-----------|----------|
| **Token Bucket** | Steady rate + burst allowance (this demo) |
| **Leaky Bucket** | Fixed output rate, queues overflow |
| **Fixed Window** | Count per time window; simple but boundary spikes |
| **`golang.org/x/time/rate`** | Production-grade limiter in the Go extended library |

## Run the Demo

```bash
go run ./patterns/06-rate-limiter/
```

6 requests at 2/sec with burst 2 — first two fire immediately, rest spaced ~500ms apart.

## Related Patterns

- **Semaphore** — limits concurrency, not rate over time
- **Producer-Consumer** — rate limiter often sits before the producer
- **Context Cancellation** — combine timeout with rate limiting for bounded waits
