// what happens when you try to close a nil channel.

package main

import "fmt"

func main() {

	var ch chan int
	fmt.Println("Check channel is nil ", ch == nil)
	close(ch)

}
