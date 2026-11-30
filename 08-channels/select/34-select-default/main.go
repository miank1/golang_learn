// difference between blocking and non-blocking select.

package main

import "fmt"

func main() {
	ch := make(chan int)
	start := make(chan struct{})

	go func() {
		<-start // wait for signal
		ch <- 100
	}()

	select {
	case value := <-ch:
		fmt.Println(value)

	default:
		fmt.Println("No data available")
	}

	start <- struct{}{}
	select {
	case value := <-ch:
		fmt.Println("Second select received", value)
	}

}
