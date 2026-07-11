package main

import (
	"fmt"
	"time"
)

// OrDone wraps a channel and returns a channel that also closes when done signals.
func OrDone[T any](done <-chan struct{}, c <-chan T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for {
			select {
			case <-done:
				return
			case v, ok := <-c:
				if !ok {
					return
				}
				select {
				case out <- v:
				case <-done:
					return
				}
			}
		}
	}()
	return out
}

// Race returns the value from whichever channel sends first.
func Race[T any](channels ...<-chan T) (T, int) {
	switch len(channels) {
	case 0:
		var zero T
		return zero, -1
	case 1:
		return <-channels[0], 0
	}

	// Multiplex with select for 2+ channels
	cases := make([]<-chan T, len(channels))
	copy(cases, channels)

	// Build dynamic select using reflection-free approach for demo (max 4 sources)
	type result struct {
		val T
		idx int
	}
	out := make(chan result, len(channels))

	for i, ch := range channels {
		go func(idx int, c <-chan T) {
			v := <-c
			out <- result{val: v, idx: idx}
		}(i, ch)
	}

	r := <-out
	return r.val, r.idx
}

// TimeoutAfter returns a channel that receives one value after d, then closes.
func TimeoutAfter(d time.Duration) <-chan time.Time {
	return time.After(d)
}

func main() {
	fmt.Println("=== First Response Wins (Race) ===")
	{
		fast := make(chan string)
		slow := make(chan string)

		go func() {
			time.Sleep(50 * time.Millisecond)
			fast <- "fast service"
		}()
		go func() {
			time.Sleep(200 * time.Millisecond)
			slow <- "slow service"
		}()

		select {
		case msg := <-fast:
			fmt.Println("winner:", msg)
		case msg := <-slow:
			fmt.Println("winner:", msg)
		}
	}

	fmt.Println("\n=== Select with Timeout ===")
	{
		work := make(chan string)
		go func() {
			time.Sleep(300 * time.Millisecond)
			work <- "done"
		}()

		select {
		case result := <-work:
			fmt.Println("work finished:", result)
		case <-TimeoutAfter(100 * time.Millisecond):
			fmt.Println("timed out waiting for work")
		}
	}

	fmt.Println("\n=== OrDone — cancelable receive ===")
	{
		done := make(chan struct{})
		source := make(chan int)

		go func() {
			for i := 1; i <= 100; i++ {
				source <- i
				time.Sleep(10 * time.Millisecond)
			}
			close(source)
		}()

		go func() {
			time.Sleep(55 * time.Millisecond)
			close(done)
		}()

		for v := range OrDone(done, source) {
			fmt.Println("received:", v)
		}
		fmt.Println("stopped by done signal")
	}

	fmt.Println("\n=== Default Case (non-blocking) ===")
	{
		ch := make(chan int, 1)
		select {
		case v := <-ch:
			fmt.Println("got", v)
		default:
			fmt.Println("no data ready — continuing without blocking")
		}
	}
}
