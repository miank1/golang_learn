// how len(ch) changes dynamically as values enter and leave a buffered channel.
package main

import "fmt"

func main() {

	ch := make(chan int, 4)
	fmt.Println("Initial Length :", len(ch))

	ch <- 10
	ch <- 20
	fmt.Println("Length :", len(ch))

	fmt.Println("Receieve One Value", <-ch)
	fmt.Println("Length :", len(ch))
	ch <- 30
	ch <- 40
	fmt.Println("Length :", len(ch))
	close(ch)
	for x := range ch {
		fmt.Println(x)
	}

	fmt.Println("Final Length :", len(ch))

}
