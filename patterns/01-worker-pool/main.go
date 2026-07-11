package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Job represents a unit of work.
type Job struct {
	ID int
}

// Result holds the outcome of processing a job.
type Result struct {
	JobID  int
	Output string
}

// Pool runs a fixed number of workers that consume jobs from jobsCh.
type Pool struct {
	workers int
}

// NewPool creates a worker pool with the given number of workers.
func NewPool(workers int) *Pool {
	return &Pool{workers: workers}
}

// Run starts workers and returns a channel of results. Callers must close jobsCh
// when no more jobs will be sent; the result channel is closed after all jobs finish.
func (p *Pool) Run(ctx context.Context, jobsCh <-chan Job) <-chan Result {
	results := make(chan Result)

	var wg sync.WaitGroup
	wg.Add(p.workers)

	for i := 0; i < p.workers; i++ {
		workerID := i + 1
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobsCh:
					if !ok {
						return
					}
					results <- Result{
						JobID:  job.ID,
						Output: fmt.Sprintf("worker-%d processed job-%d", workerID, job.ID),
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	jobs := make(chan Job, 10)
	pool := NewPool(3)

	go func() {
		for i := 1; i <= 10; i++ {
			jobs <- Job{ID: i}
		}
		close(jobs)
	}()

	for result := range pool.Run(ctx, jobs) {
		fmt.Println(result.Output)
	}
}
