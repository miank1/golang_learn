// Two channels - You want to combine their outputs into one channel.

package main

import (
	"fmt"
	"sync"
)

func main() {

	ch1 := make(chan int, 3)
	ch2 := make(chan int, 3)

	// Producer 1
	go func() {
		for i := 1; i <= 3; i++ {
			ch1 <- i
		}
		close(ch1)
	}()

	// Producer 2
	go func() {
		for i := 4; i <= 6; i++ {
			ch2 <- i
		}
		close(ch2)
	}()

	result := fanIn(ch1, ch2)

	for x := range result {
		fmt.Println(x)
	}
}

func fanIn(ch1, ch2 <-chan int) <-chan int {

	result := make(chan int)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()

		for x := range ch1 {
			result <- x
		}
	}()

	go func() {
		defer wg.Done()

		for x := range ch2 {
			result <- x
		}
	}()

	// Close output after both forwarders finish
	go func() {
		wg.Wait()
		close(result)
	}()

	return result
}
