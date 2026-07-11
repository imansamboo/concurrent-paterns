package main

import (
	"fmt"
	"sync"
)

// SafeCounter protects a counter with sync.Mutex.
type SafeCounter struct {
	mu    sync.Mutex
	value int
}

func (c *SafeCounter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

// RWMutexCounter uses read-write lock for read-heavy workloads.
type RWMutexCounter struct {
	mu    sync.RWMutex
	value int
}

func (c *RWMutexCounter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

func (c *RWMutexCounter) Value() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.value
}

// UnsafeCounter has no synchronization — for demonstration of the race.
type UnsafeCounter struct {
	value int
}

func (c *UnsafeCounter) Inc() {
	c.value++
}

func main() {
	const goroutines = 100
	const increments = 1000

	// Mutex-protected counter — always correct
	var safe SafeCounter
	var wg sync.WaitGroup
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range increments {
				safe.Inc()
			}
		}()
	}
	wg.Wait()
	fmt.Printf("SafeCounter:   %d (expected %d)\n", safe.Value(), goroutines*increments)

	// RWMutex counter — same result, optimized for concurrent reads
	var rwSafe RWMutexCounter
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range increments {
				rwSafe.Inc()
			}
		}()
	}
	wg.Wait()
	fmt.Printf("RWMutexCounter: %d (expected %d)\n", rwSafe.Value(), goroutines*increments)

	// Unsafe — data race, result unpredictable (do not use in production)
	var unsafe UnsafeCounter
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range increments {
				unsafe.Inc()
			}
		}()
	}
	wg.Wait()
	fmt.Printf("UnsafeCounter:  %d (expected %d, likely lower due to race)\n",
		unsafe.value, goroutines*increments)
}
