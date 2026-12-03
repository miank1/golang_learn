// Its a sequence of processing stages.

package main

import "fmt"

func generateNumbers() <-chan int {
	ch := make(chan int, 5)
	for i := 1; i <= 5; i++ {
		ch <- i
	}

	close(ch)
	return ch
}

func squareNumber(input <-chan int) <-chan int {

	output := make(chan int, 5)
	go func() {
		for x := range input {
			output <- x * x
		}
		close(output) // close inside the goroutine rather than outside the goroutine.
	}()

	return output
}

func filterEven(input <-chan int) <-chan int {
	output := make(chan int, 5)

	go func() {
		for x := range input {
			if x%2 == 0 {
				output <- x
			}
		}
		close(output)
	}()

	return output
}

func multiplyBy10(input <-chan int) <-chan int {

	output := make(chan int, 5)

	go func() {
		for x := range input {
			output <- x * 10
		}

		close(output)
	}()

	return output
}
func main() {

	result := generateNumbers()
	squared := squareNumber(result)
	evenNumbers := filterEven(squared)
	multiplied := multiplyBy10(evenNumbers)

	for x := range multiplied {
		fmt.Println(x)
	}
}
