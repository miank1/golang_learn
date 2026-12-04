// Worker Pool Pattern - Build a program that processes 10 jobs using 3 workers

package main

import (
	"fmt"
	"sync"
)

func worker(id int, jobs <-chan int, result chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	for x := range jobs {
		fmt.Printf("Worker %d is procesing %d job \n ", id, x)
		result <- x * x
	}
}

func main() {
	jobs := make(chan int, 10)
	result := make(chan int, 10)

	var wg sync.WaitGroup

	// inserting 10 jobs in jobs channel
	go func() {
		for i := 1; i <= 10; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	wg.Add(3)
	// running 3 workers for 10 jobs
	for i := 1; i <= 3; i++ {
		go worker(i, jobs, result, &wg)
	}

	go func() {
		wg.Wait()
		close(result)
	}()

	for x := range result {
		fmt.Printf("Result is %d \n", x)
	}

}
