package main

import (
	"fmt"
	"sync"
)

func ping(ch chan bool, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 5; i++ {
		<-ch
		fmt.Println("Ping")
		ch <- true
	}
}

func pong(ch chan bool, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 5; i++ {
		ch <- true
		fmt.Println("Pong")
		<-ch
	}
}

func main() {
	ch := make(chan bool, 1)
	var wg sync.WaitGroup
	wg.Add(2)
	ch <- true
	go ping(ch, &wg)
	go pong(ch, &wg)

	wg.Wait()
}
