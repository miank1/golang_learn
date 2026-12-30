package main

import "fmt"

func print(ch chan int) {
	for i := 1; i <= 5; i++ {
		ch <- i
	}
	close(ch)
}

func main() {
	ch := make(chan int)

	go print(ch)

	for x := range ch {
		fmt.Println(x)
	}
}
