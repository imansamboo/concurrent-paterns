package main

import (
	"fmt"
	"sync"
	"time"
)

// TokenBucket implements a simple rate limiter allowing burstSize tokens,
// refilled at rate tokens per second.
type TokenBucket struct {
	tokens   chan struct{}
	rate     time.Duration // interval between token additions
	burst    int
	stop     chan struct{}
	stopOnce sync.Once
}

// NewTokenBucket creates a rate limiter. rate is tokens per second, burst is max bucket size.
func NewTokenBucket(ratePerSec int, burst int) *TokenBucket {
	if burst < 1 {
		burst = 1
	}
	tb := &TokenBucket{
		tokens: make(chan struct{}, burst),
		rate:   time.Second / time.Duration(ratePerSec),
		burst:  burst,
		stop:   make(chan struct{}),
	}

	// Pre-fill bucket
	for i := 0; i < burst; i++ {
		tb.tokens <- struct{}{}
	}

	go tb.refill()
	return tb
}

func (tb *TokenBucket) refill() {
	ticker := time.NewTicker(tb.rate)
	defer ticker.Stop()
	for {
		select {
		case <-tb.stop:
			return
		case <-ticker.C:
			select {
			case tb.tokens <- struct{}{}:
			default: // bucket full
			}
		}
	}
}

// Wait blocks until a token is available.
func (tb *TokenBucket) Wait() {
	<-tb.tokens
}

// Close stops the refill goroutine.
func (tb *TokenBucket) Close() {
	tb.stopOnce.Do(func() { close(tb.stop) })
}

func main() {
	// Allow 2 requests per second with burst of 2
	limiter := NewTokenBucket(2, 2)
	defer limiter.Close()

	start := time.Now()
	for i := 1; i <= 6; i++ {
		limiter.Wait()
		elapsed := time.Since(start).Round(time.Millisecond)
		fmt.Printf("request-%d allowed at %v\n", i, elapsed)
	}
}
