package main

import (
	"fmt"
)

// Generate produces integers from start up to (but not including) end.
func Generate(start, end int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := start; i < end; i++ {
			out <- i
		}
	}()
	return out
}

// Square reads integers, squares them, and forwards results.
func Square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

// FilterEven keeps only even values from the input stream.
func FilterEven(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			if n%2 == 0 {
				out <- n
			}
		}
	}()
	return out
}

func main() {
	// Pipeline: Generate → Square → FilterEven
	numbers := Generate(1, 11)
	squared := Square(numbers)
	evens := FilterEven(squared)

	fmt.Println("Even squares from 1²..10²:")
	for v := range evens {
		fmt.Println(v)
	}
}
