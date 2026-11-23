// who should close a channel when multiple goroutines are sending values?

package main

import (
	"fmt"
	"sync"
)

func main() {

	ch := make(chan int, 5)

	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		ch <- 1
		ch <- 2
	}()

	go func() {
		defer wg.Done()
		ch <- 3
		ch <- 4
	}()

	go func() {
		defer wg.Done()
		ch <- 5
	}()

	go func() {
		wg.Wait()
		close(ch)
	}()

	for x := range ch {
		fmt.Println("values :", x)
	}

}
