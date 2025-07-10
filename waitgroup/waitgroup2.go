package main

import (
	"math/rand"
	"sync"
	"time"
)

func main()  {
	wg := &sync.WaitGroup{}

	totalJobs := 100
	wg.Add(totalJobs) // Add the total number of jobs to the wait group
	for i := 0; i < totalJobs; i++ {
		// must pass wg to the function
		go doTask(wg, i)
	}
	wg.Wait() // Wait for all goroutines to finish
	println("All tasks completed")

}


func doTask(wg *sync.WaitGroup, jobID int) {
	// defer wg.Done() // Decrement the counter when the goroutine completes
	defer func(){
		println("Task", jobID, "is completed")
		wg.Done() // Decrement the counter when the goroutine completes
	}()

	println("Starting task", jobID)
	// Simulate some work with a sleep time
	sleepTime := rand.Intn(5) + 1 // Random sleep time between 1 and 5 seconds
	println("Task", jobID, "will sleep for", sleepTime, "seconds")
	time.Sleep(time.Duration(sleepTime) * time.Second)
	// println("Completed task", jobID)
}
