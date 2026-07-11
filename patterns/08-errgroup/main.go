package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Group coordinates a set of goroutines and returns the first error encountered.
// This mirrors golang.org/x/sync/errgroup without external dependencies.
type Group struct {
	wg     sync.WaitGroup
	errOnce sync.Once
	err    error
}

// Go runs fn in a new goroutine. The first non-nil error is retained.
func (g *Group) Go(fn func() error) {
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if err := fn(); err != nil {
			g.errOnce.Do(func() { g.err = err })
		}
	}()
}

// Wait blocks until all goroutines finish and returns the first error.
func (g *Group) Wait() error {
	g.wg.Wait()
	return g.err
}

// GroupWithContext cancels ctx when any goroutine returns an error.
type GroupWithContext struct {
	Group
	ctx    context.Context
	cancel context.CancelFunc
}

// WithContext returns a Group tied to a derived context.
func WithContext(ctx context.Context) (*GroupWithContext, context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	return &GroupWithContext{ctx: ctx, cancel: cancel}, ctx
}

func (g *GroupWithContext) Go(fn func(context.Context) error) {
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if err := fn(g.ctx); err != nil {
			g.errOnce.Do(func() {
				g.err = err
				g.cancel()
			})
		}
	}()
}

func (g *GroupWithContext) Wait() error {
	g.wg.Wait()
	g.cancel()
	return g.err
}

var errSimulated = errors.New("simulated failure")

func main() {
	fmt.Println("=== Basic ErrGroup ===")
	{
		var g Group
		for i := 1; i <= 3; i++ {
			id := i
			g.Go(func() error {
				if id == 2 {
					return fmt.Errorf("task-%d failed: %w", id, errSimulated)
				}
				fmt.Printf("task-%d ok\n", id)
				return nil
			})
		}
		if err := g.Wait(); err != nil {
			fmt.Println("first error:", err)
		}
	}

	fmt.Println("\n=== ErrGroup with Context ===")
	{
		g, _ := WithContext(context.Background())
		for i := 1; i <= 4; i++ {
			id := i
			g.Go(func(ctx context.Context) error {
				select {
				case <-ctx.Done():
					fmt.Printf("task-%d cancelled\n", id)
					return ctx.Err()
				default:
					if id == 3 {
						return fmt.Errorf("task-%d failed", id)
					}
					fmt.Printf("task-%d ok\n", id)
					return nil
				}
			})
		}
		if err := g.Wait(); err != nil {
			fmt.Println("group error:", err)
		}
	}
}
