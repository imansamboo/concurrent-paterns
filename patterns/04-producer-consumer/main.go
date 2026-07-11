package main

import (
	"fmt"
	"sync"
	"time"
)

const (
	numProducers = 2
	numConsumers = 3
	bufferSize   = 5
)

// Producer generates items and sends them to the shared channel.
func Producer(id int, out chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= 5; i++ {
		item := fmt.Sprintf("producer-%d item-%d", id, i)
		out <- item
		time.Sleep(50 * time.Millisecond)
	}
}

// Consumer reads items from the shared channel until it is closed.
func Consumer(id int, in <-chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	for item := range in {
		fmt.Printf("consumer-%d received: %s\n", id, item)
		time.Sleep(80 * time.Millisecond)
	}
}

func main() {
	// Buffered channel decouples producer and consumer speeds.
	items := make(chan string, bufferSize)

	var prodWG sync.WaitGroup
	for i := 1; i <= numProducers; i++ {
		prodWG.Add(1)
		go Producer(i, items, &prodWG)
	}

	// Close channel after all producers finish — signals consumers to exit.
	go func() {
		prodWG.Wait()
		close(items)
	}()

	var consWG sync.WaitGroup
	for i := 1; i <= numConsumers; i++ {
		consWG.Add(1)
		go Consumer(i, items, &consWG)
	}

	consWG.Wait()
	fmt.Println("all items consumed")
}
