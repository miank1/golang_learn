// where one sender broadcasts a notification to 5 workers.

package main

import (
	"fmt"
	"sync"
)

func worker(id int, done <-chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()

	// Wait until the broadcast signal is received.
	<-done

	fmt.Printf("Worker %d received notification\n", id)
}

func main() {

	done := make(chan struct{})

	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go worker(i, done, &wg)
	}

	close(done)
	wg.Wait()

	fmt.Println("All workers notified.")
}
