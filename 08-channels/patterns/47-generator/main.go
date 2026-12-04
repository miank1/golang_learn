// Its a function which produces values and sends them through a channel

package main

import "fmt"

func generateNumbers() <-chan int {

	ch := make(chan int, 5)

	go func() {
		for i := 1; i <= 5; i++ {
			ch <- i
		}
		close(ch)
	}()

	return ch

}

func main() {

	result := generateNumbers()

	for x := range result {
		fmt.Println(x)
	}

}
