// Multiple producers - Go program with two producer goroutines and one consumer goroutine.

package main

import (
	"fmt"
	"sync"
)

func prodcuer_1(ch chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	ch <- 101
	ch <- 102
	ch <- 103
	ch <- 104
	ch <- 105
}

func producer_2(ch chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	ch <- 201
	ch <- 202
	ch <- 203
	ch <- 204
	ch <- 205

}

func consumer(ch chan int) {
	for x := range ch {
		fmt.Println(x)
	}
}

func main() {

	ch := make(chan int, 10)
	var wg sync.WaitGroup

	wg.Add(2)
	go prodcuer_1(ch, &wg)
	go producer_2(ch, &wg)

	go func() {
		wg.Wait()
		close(ch)
	}()

	consumer(ch)

	wg.Wait()
}
