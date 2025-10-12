package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func square(wg *sync.WaitGroup, n int, resultChan chan int) {
	defer wg.Done()
	result := n * n
	// random integer n where 0 <= n < 5
	randomSeconds := rand.Intn(5)

	time.Sleep(time.Duration(randomSeconds) * time.Second) // Simulate a time-consuming task
	resultChan <- result
}

func main() {
	numbers := []int{2, 3, 4, 5, 6}
	resultChan := make(chan int)
	var wg sync.WaitGroup

	// Launch goroutines
	for _, num := range numbers {
		wg.Add(1)
		go square(&wg, num, resultChan)
	}

	// Start a goroutine to wait for all square calculations to finish,
	// and then close the result channel.
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Read from the channel until it's closed.
	// This loop will automatically terminate when the channel is closed.
	for squaredValue := range resultChan {
		fmt.Println("Squared value:", squaredValue)
	}
	fmt.Println("--------------------------------------------------")

	hello := "Hello, World! Simulate typing..."
	for _, char := range hello {
		fmt.Printf("%c", char)
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Println()
}
