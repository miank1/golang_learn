// three producer goroutines sending integers to one shared channel and one consumer receiving them.

package main

import (
	"fmt"
	"sync"
)

func startProducer(ch chan<- int, values []int, wg *sync.WaitGroup) {
	defer wg.Done()

	for _, value := range values {
		ch <- value
	}
}

func startConsumer(ch <-chan int) {
	for x := range ch {
		fmt.Println("Consuming values ", x)
	}
}

func main() {

	ch := make(chan int, 9)
	var wg sync.WaitGroup
	wg.Add(3)

	producer1 := []int{1, 2, 3}
	producer2 := []int{4, 5, 6}
	producer3 := []int{7, 8, 9}

	go startProducer(ch, producer1, &wg)
	go startProducer(ch, producer2, &wg)
	go startProducer(ch, producer3, &wg)

	go func() {
		wg.Wait()
		close(ch)
	}()

	startConsumer(ch)
}
