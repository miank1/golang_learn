// Select with Default

package main

import "fmt"

func main() {
	ch1 := make(chan int)

	select {
	case result := <-ch1:
		fmt.Println(result)
	default:
		fmt.Println("Default case executed: No channel communication available")
	}

}
