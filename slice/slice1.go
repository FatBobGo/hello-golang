package main

import (
	"fmt"
	"time"
)

func main()  {
	type webStatus struct {
		web string
		status string
		lastCheckTime time.Time
	}

	var webStatusSlice []webStatus
	webStatusSlice = append(webStatusSlice, webStatus{"example.com", "up", time.Now()})
	webStatusSlice = append(webStatusSlice, webStatus{"example.org", "down", time.Now()})
	webStatusSlice = append(webStatusSlice, webStatus{"example.net", "up", time.Now()})

	log("Web Status Information")

	for _, ws := range webStatusSlice {
		fmt.Printf("Web: %s, Status: %s, Last Check: %s\n", ws.web, ws.status, ws.lastCheckTime.Format(time.RFC3339))
	}
	
}

func log(message string) {
	currentTime := time.Now().Format(time.RFC3339Nano)
	fmt.Printf("[%s] %s\n", currentTime, message)

	for i:= 0; i < len(currentTime) + len(message) + 3; i++ {
		fmt.Print("-")
	}
	fmt.Println()
}