package main

import (
	"fmt"
	"sync"
)

func main() {
	ch := make(chan int)

	var wg sync.WaitGroup
	wg.Add(1)

	// Sender
	go func() {
		defer wg.Done()

		ch <- 10
		ch <- 20

		close(ch)
	}()

	// Receiver
	fmt.Println("Value Received:", <-ch)
	fmt.Println("Value Received:", <-ch)

	// Ensure sender has closed the channel
	wg.Wait()

	// Attempt to send to a closed channel
	ch <- 30
}
