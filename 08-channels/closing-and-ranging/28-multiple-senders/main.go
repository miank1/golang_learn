// Build a program where multiple goroutines send values into one shared channel.

package main

import (
	"fmt"
	"sync"
)

func main() {
	ch := make(chan int)

	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		ch <- 10
		ch <- 20
		ch <- 30
	}()

	go func() {
		defer wg.Done()
		ch <- 40
		ch <- 50
		ch <- 60
	}()

	go func() {
		defer wg.Done()
		ch <- 70
		ch <- 80
		ch <- 90
	}()

	go func() {
		wg.Wait()
		close(ch)
	}()

	for x := range ch {
		fmt.Println(x)
	}
}
