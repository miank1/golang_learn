// Create one buffered channel and send 10 values into it.
// Start 3 receiver goroutines. Each receiver should read values from the same channel and print:

package main

import (
	"fmt"
	"sync"
)

func main() {
	ch := make(chan int, 10)

	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		for i := 1; i <= 10; i++ {
			fmt.Println(i)
		}
		close(ch)
	}()

	go func() {
		defer wg.Done()
		for x := range ch {
			fmt.Println("Receiver 1 received :", x)

		}

	}()

	go func() {
		defer wg.Done()
		for x := range ch {
			fmt.Println("Receiver 1 received :", x)
		}
	}()

	go func() {
		defer wg.Done()
		for x := range ch {
			fmt.Println("Receiver 1 received :", x)
		}
	}()

	wg.Wait()
}
