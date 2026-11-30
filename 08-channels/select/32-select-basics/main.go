// Go program using two channels and one select statement.

package main

import "fmt"

func main() {

	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		ch1 <- 100
	}()

	go func() {
		ch2 <- 200
	}()

	result := 0

	select {
	case result = <-ch1:
		fmt.Println("Received from ch1 ", result)
	case result = <-ch2:
		fmt.Println("Received from ch2 ", result)
	}

}
