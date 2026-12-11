// one input channel distributes values across multiple output channels.

package main

import "fmt"

func demultiplexer(input <-chan int, output1, output2, output3 chan<- int) {

	counter := 0
	for x := range input {
		if counter%3 == 0 {
			output1 <- x
		} else if counter%3 == 1 {
			output2 <- x
		} else {
			output3 <- x
		}
		counter++
	}
	close(output1)
	close(output2)
	close(output3)
}

func main() {

	input := make(chan int, 10)
	output_1 := make(chan int, 10)
	output_2 := make(chan int, 10)
	output_3 := make(chan int, 10)

	for i := 1; i <= 10; i++ {
		input <- i
	}
	close(input)

	demultiplexer(input, output_1, output_2, output_3)

	for x := range output_1 {
		fmt.Println("Output 1", x)
	}

	for x := range output_2 {
		fmt.Println("Output 2", x)
	}
	for x := range output_3 {
		fmt.Println("Output 3", x)
	}

}
