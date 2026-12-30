package main

import (
	"fmt"
	"sync"
)

func print(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}
}

func main() {

	var wg sync.WaitGroup
	wg.Add(1)

	go print(&wg)

	for i := 6; i <= 10; i++ {
		fmt.Println(i)
	}

	wg.Wait()

}
