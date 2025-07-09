package main

import (
	"sync"
	"time"
)

func main()  {
	println("--------------------------------------------------")
	// var wg1 sync.WaitGroup
	// wg1 := new(sync.WaitGroup) // Create a new WaitGroup
	// wg1 := &sync.WaitGroup{}
	var wg1 = &sync.WaitGroup{}

	wg1.Add(2) // Add two goroutines to the wait group
	go func() {
		println("Goroutine 1 is running & wait for 2 seconds")
		sleepTime := 2 // Simulate some work with a sleep time
		time.Sleep(time.Duration(sleepTime) * time.Second)
		
		defer wg1.Done() // Decrement the counter when the goroutine completes
		println("Goroutine 1 is completed")
	}()

	go func() {
		println("Goroutine 2 is running & wait for 4 seconds")
		sleepTime := 4 // Simulate some work with a sleep time
		time.Sleep(time.Duration(sleepTime) * time.Second)
		defer wg1.Done() // Decrement the counter when the goroutine completes
		println("Goroutine 2 is completed")
	}()

	wg1.Wait() // Wait for all goroutines to finish
	println("--------------------------------------------------")
	println("All goroutines have completed")
	println("Main function is exiting")
	println("End of program")
}