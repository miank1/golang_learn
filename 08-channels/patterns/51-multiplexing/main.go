// - Multiplexing: Multiple input channels → One output channel.
// - Demultiplexing: One input channel → Multiple output channels.

package main

import (
	"fmt"
	"sync"
)

func producer_1(ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= 5; i++ {
		ch <- i
	}
	close(ch)

}

func producer_2(ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 6; i <= 10; i++ {
		ch <- i
	}
	close(ch)
}

func producer_3(ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 11; i <= 15; i++ {
		ch <- i
	}
	close(ch)
}

func multiplexer(ch1, ch2, ch3 <-chan int, result chan<- int, wg *sync.WaitGroup) {

	defer wg.Done()

	for value := range ch1 {
		result <- value
	}

	for value := range ch2 {
		result <- value
	}

	for value := range ch3 {
		result <- value
	}

}

func main() {

	ch1 := make(chan int, 5)
	ch2 := make(chan int, 5)
	ch3 := make(chan int, 5)
	result := make(chan int, 15)

	var wg sync.WaitGroup
	wg.Add(3)

	go producer_1(ch1, &wg)
	go producer_2(ch2, &wg)
	go producer_3(ch3, &wg)

	var muxwg sync.WaitGroup
	muxwg.Add(1)

	go multiplexer(ch1, ch2, ch3, result, &muxwg)

	go func() {
		wg.Wait()
		muxwg.Wait()
		close(result)
	}()

	for value := range result {
		fmt.Println(value)
	}

}
