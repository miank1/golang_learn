// Understand when a sender blocks because a buffered channel is full.

package main

import "fmt"

func main() {
	ch := make(chan int, 2)
	ch <- 10
	ch <- 20

	fmt.Println("Sending 30...")

	go func() {
		ch <- 30
	}()

	fmt.Println("Received:", <-ch)

}
