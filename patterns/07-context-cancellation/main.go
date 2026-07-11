package main

import (
	"context"
	"fmt"
	"time"
)

// Fetch simulates a long-running operation that respects context cancellation.
func Fetch(ctx context.Context, name string, duration time.Duration) error {
	select {
	case <-time.After(duration):
		fmt.Printf("%s: completed\n", name)
		return nil
	case <-ctx.Done():
		fmt.Printf("%s: cancelled (%v)\n", name, ctx.Err())
		return ctx.Err()
	}
}

func main() {
	fmt.Println("=== Timeout ===")
	{
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		_ = Fetch(ctx, "slow-fetch", 1*time.Second)
	}

	fmt.Println("\n=== Manual Cancel ===")
	{
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			time.Sleep(100 * time.Millisecond)
			cancel()
		}()
		_ = Fetch(ctx, "cancelled-fetch", 2*time.Second)
	}

	fmt.Println("\n=== Deadline ===")
	{
		deadline := time.Now().Add(200 * time.Millisecond)
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		defer cancel()
		_ = Fetch(ctx, "deadline-fetch", 500*time.Millisecond)
	}

	fmt.Println("\n=== Parent propagates to children ===")
	{
		ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
		defer cancel()

		childCtx, childCancel := context.WithCancel(ctx)
		defer childCancel()

		done := make(chan struct{})
		go func() {
			_ = Fetch(childCtx, "child-worker", 1*time.Second)
			close(done)
		}()

		<-done
	}
}
