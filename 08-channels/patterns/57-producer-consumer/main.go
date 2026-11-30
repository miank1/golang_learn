// The channel acts as a communication bridge between the producer and consumer.
package main

import (
	"fmt"
	"sync"
)

func producer(ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	ch <- 101
	ch <- 102
	ch <- 103
	ch <- 104
	ch <- 105

	close(ch)
}

func consumer(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	for x := range ch {
		fmt.Println(x)
	}
}

func main() {

	ch := make(chan int, 5)

	var wg sync.WaitGroup
	wg.Add(2)
	go producer(ch, &wg)
	go consumer(ch, &wg)

	wg.Wait()
}
