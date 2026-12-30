Write a Go program that:
1. Starts a goroutine.
2. The goroutine prints numbers from 1 to 5.
3. The main() function prints numbers from 6 to 10.
4. Both should execute concurrently.
Constraint: Use sync.WaitGroup to ensure the main function waits for the goroutine to finish.