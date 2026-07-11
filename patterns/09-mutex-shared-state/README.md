# Mutex & Shared State

## Overview

When multiple goroutines access **shared mutable state**, you must synchronize access to avoid **data races** — undefined behavior where concurrent reads and writes corrupt memory. Go provides `sync.Mutex` and `sync.RWMutex` for this purpose.

## Problem It Solves

- Counters, caches, and maps updated from many goroutines
- Invariants broken when two goroutines modify the same struct fields simultaneously
- Read-heavy shared data where exclusive locks would be too contended

## How It Works

```
goroutine A ──► Lock() ──► read/write state ──► Unlock()
goroutine B ──► Lock() ──► (blocks until A unlocks) ──► ...
```

### sync.Mutex

Exclusive lock — only one goroutine at a time.

### sync.RWMutex

- **RLock** — multiple readers concurrently
- **Lock** — exclusive writer; blocks all readers and writers

Use RWMutex when reads dominate writes (caches, config snapshots).

## Implementation Highlights

```go
type SafeCounter struct {
    mu    sync.Mutex
    value int
}

func (c *SafeCounter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.value++
}
```

Always **`defer Unlock()`** immediately after `Lock()` to avoid deadlocks on panic or early return.

## When to Use

| Tool | Scenario |
|------|----------|
| `sync.Mutex` | General read/write protection |
| `sync.RWMutex` | Many readers, few writers |
| `sync/atomic` | Simple numeric counters (lock-free) |
| Channels | Ownership transfer instead of shared memory |

## Go Proverb

> *"Do not communicate by sharing memory; share memory by communicating."*

Prefer channels when one goroutine owns the data. Use mutexes when state is genuinely shared (caches, connection pools, registries).

## Trade-offs

| Pros | Cons |
|------|------|
| Simple, fast for moderate contention | Easy to forget a lock → data race |
| RWMutex scales read-heavy paths | Deadlock if lock ordering is inconsistent |
| Well-understood semantics | Coarse locks hurt parallelism |

## Detecting Races

Run tests with the race detector:

```bash
go run -race ./patterns/09-mutex-shared-state/
```

The unsafe counter in the demo will report a race.

## Run the Demo

```bash
go run ./patterns/09-mutex-shared-state/
```

Safe counters reach 100,000; the unsafe counter typically falls short.

## Related Patterns

- **Semaphore** — mutex is a semaphore of capacity 1
- **Producer-Consumer** — avoids shared state by passing ownership via channels
- **Worker Pool** — workers may share state protected by mutex
