// Multiple producers - Go program with two producer goroutines and one consumer goroutine.

package main

func prodcuer_1(ch chan int) {
	ch <- 101
	ch <- 102
	ch <- 103
	ch <- 104
	ch <- 105

	close(ch)
}

func producer_2(ch chan int) {
	ch <- 201
	ch <- 202
	ch <- 203
	ch <- 204
	ch <- 205

	close(ch)
}

func main() {

}
