Write a Go program that:
1. Creates an unbuffered integer channel.
2. Starts a goroutine that sends numbers 1 to 5.
3. Receives those numbers in main().
4. Prints each received number.
5. Closes the channel after sending all values.