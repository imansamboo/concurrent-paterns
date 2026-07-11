package main

import (
	"fmt"
	"sync"
	"time"
)

// Semaphore limits concurrent goroutines using a buffered channel of tokens.
type Semaphore struct {
	tokens chan struct{}
}

// NewSemaphore creates a semaphore allowing at most n concurrent holders.
func NewSemaphore(n int) *Semaphore {
	return &Semaphore{tokens: make(chan struct{}, n)}
}

// Acquire blocks until a token is available or the semaphore is closed.
func (s *Semaphore) Acquire() {
	s.tokens <- struct{}{}
}

// Release returns a token, allowing another goroutine to acquire.
func (s *Semaphore) Release() {
	<-s.tokens
}

func main() {
	const maxConcurrent = 3
	sem := NewSemaphore(maxConcurrent)

	var wg sync.WaitGroup
	var mu sync.Mutex
	active := 0
	maxObserved := 0

	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			sem.Acquire()
			defer sem.Release()

			mu.Lock()
			active++
			if active > maxObserved {
				maxObserved = active
			}
			current := active
			mu.Unlock()

			fmt.Printf("task-%d started (active: %d)\n", id, current)
			time.Sleep(200 * time.Millisecond)

			mu.Lock()
			active--
			mu.Unlock()
			fmt.Printf("task-%d done\n", id)
		}(i)
	}

	wg.Wait()
	fmt.Printf("max concurrent tasks observed: %d (limit: %d)\n", maxObserved, maxConcurrent)
}
