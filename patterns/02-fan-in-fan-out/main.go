package main

import (
	"fmt"
	"sync"
)

// FanOut distributes input values to multiple worker goroutines.
// Each worker applies fn and sends results to its own output channel.
func FanOut[T, R any](inputs <-chan T, workers int, fn func(T) R) []<-chan R {
	outputs := make([]<-chan R, workers)

	for i := 0; i < workers; i++ {
		out := make(chan R)
		outputs[i] = out

		go func(ch chan R) {
			defer close(ch)
			for v := range inputs {
				ch <- fn(v)
			}
		}(out)
	}

	return outputs
}

// FanIn merges multiple input channels into a single output channel.
func FanIn[T any](inputs ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup

	merge := func(ch <-chan T) {
		defer wg.Done()
		for v := range ch {
			out <- v
		}
	}

	wg.Add(len(inputs))
	for _, ch := range inputs {
		go merge(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func main() {
	inputs := make(chan int)
	go func() {
		for i := 1; i <= 12; i++ {
			inputs <- i
		}
		close(inputs)
	}()

	// Fan-out: 3 workers square each number
	workers := FanOut(inputs, 3, func(n int) int {
		return n * n
	})

	// Fan-in: merge all worker outputs
	merged := FanIn(workers...)

	for result := range merged {
		fmt.Println(result)
	}
}
