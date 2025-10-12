package main

import "fmt"

func square2(inChan chan int, outChan chan int) {
	num := <- inChan
	outChan <- num * num
}

func main()  {
	numbers := []int{2, 3, 4, 5, 6}
	inChan := make(chan int)
	outChan := make(chan int)
	go square2(inChan, outChan)

	// Launch goroutines
	for _, num := range numbers {
		fmt.Println("Sending number:", num)
		inChan <- num
	}

	// Read from the channel until it's closed.
	// This loop will automatically terminate when the channel is closed.
	for i := range outChan {
	// for range outChan {
		fmt.Println("Received squared value:")
		// squaredValue := <- outChan
		// println("Squared value:", squaredValue)
		println("Squared value:", i)
	}
	println("--------------------------------------------------")
	
}

