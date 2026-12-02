// Distribute work from one channel from multiple workers

package main

import (
	"fmt"
	"sync"
)

func producer(ch chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 1; i <= 10; i++ {
		ch <- i
	}
	close(ch)
}

func consumer_1(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	for v := range ch {
		fmt.Printf("Worker 1 processing job: %d\n", v)
	}
}

func consumer_2(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	for v := range ch {
		fmt.Printf("Worker 2 processing job: %d\n", v)
	}
}

func consumer_3(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	for v := range ch {
		fmt.Printf("Worker 3 processing job: %d\n", v)
	}
}

func main() {

	ch := make(chan int, 10)
	fmt.Println("Channel Capacity:", cap(ch))

	var wg sync.WaitGroup
	wg.Add(4)

	go producer(ch, &wg)
	go consumer_1(ch, &wg)
	go consumer_2(ch, &wg)
	go consumer_3(ch, &wg)

	wg.Wait()

}
