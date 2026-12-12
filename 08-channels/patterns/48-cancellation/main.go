// Build a Go program where a producer generates numbers from 1 to 10, and a worker processes them.
// The main goroutine should be able to cancel the worker after receiving 3 results.

package main

import "fmt"

func producer(done <-chan struct{}, input chan<- int) {

	defer close(input)

	for i := 1; i <= 10; i++ {
		select {
		case <-done:
			return
		case input <- i:
			fmt.Println("Produced:", i)
		}
	}
}

func worker(done <-chan struct{}, input <-chan int, output chan<- int) {
	defer close(output)

	for {
		select {
		case <-done:
			return
		case x, ok := <-input:
			if !ok {
				return
			}
			result := x * 2

			// Forward the result till or cancellation happens.
			select {
			case <-done:
				return
			case output <- result:
				fmt.Println("Processed:", result)
			}
		}
	}
}

func main() {

	input := make(chan int, 10)
	output := make(chan int, 10)
	done := make(chan struct{})

	go producer(done, input)
	go worker(done, input, output)

	var counter int

	for x := range output {
		counter++
		fmt.Println(x)

		if counter == 3 {
			close(done)
		}
	}

	fmt.Println("Program finished")

}
