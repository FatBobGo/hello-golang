// slice as function parameter
package main

import (
	"fmt"
	"time"
)

type webStatus struct {
	web		 string
	status	 string
	lastFailure time.Time
}


func main() {

	myWebStatusSlice := []webStatus {
		{"https://google.com", "up", time.Now()},
		{web:"https://facebook.com", status:"down", lastFailure:time.Now()},
		{web:"https://x.com", status:"up", lastFailure:time.Now()},
	}

	logWithSpliter("Example of slice as function parameter")
	printWebStatus(myWebStatusSlice)
	printWebStatusPointer(&myWebStatusSlice)

	logWithSpliter("Example of changing slice inside a function")
	fmt.Println("Adding a new web status to the slice...")
	fmt.Println("Solution 1:")
	fmt.Println("  (main)before adding:")
	printWebStatus(myWebStatusSlice)
	addWebStatus(&myWebStatusSlice, webStatus{"https://example.com", "up", time.Now()})
	fmt.Println("  (main)after adding:")
	printWebStatus(myWebStatusSlice)

	logWithSpliter("Get active status of the websites")
	activeWeb := getActiveWebs(myWebStatusSlice)
	fmt.Println("Active websites:")
	printWebStatus(activeWeb)

}

func getActiveWebs(myWebStatusSlice []webStatus) []webStatus {
	activeWebs := []webStatus{}

	for _, web := range myWebStatusSlice {
		if web.status == "up" {
			activeWebs = append(activeWebs, web)
		} 
	}
	return activeWebs
}

func addWebStatus(webStatus1 *[]webStatus, webStatus2 webStatus) {
	*webStatus1 = append(*webStatus1, webStatus2)
	fmt.Println("  (inside function addWebStatus) after adding:")
	printWebStatus(*webStatus1)
	fmt.Println()
}

func printWebStatus(webStatusSlice []webStatus) {
	message := "Web Status Information"
	fmt.Println(message)
	for i := 0; i < len(message); i++ {
		fmt.Print("-")
	}
	fmt.Println()

	for _, web := range webStatusSlice {
		fmt.Printf("Web: %s, Status: %s, Last Failure: %s\n", web.web, web.status, web.lastFailure.Format(time.RFC3339))
	}
	fmt.Println()
	fmt.Println("End of Web Status Information")
}

func printWebStatusPointer(webStatusSlice *[]webStatus) {
	message := "Web Status Information (Pointer)"
	fmt.Println(message)
	for i := 0; i < len(message); i++ {
		fmt.Print("-")
	}
	fmt.Println()

	for _, web := range *webStatusSlice {
		fmt.Printf("Web: %s, Status: %s, Last Failure: %s\n", web.web, web.status, web.lastFailure.Format(time.RFC3339))
	}
	fmt.Println()
	fmt.Println("End of Web Status Information")
}



func logWithSpliter(message string) {
	currentTime := time.Now().Format(time.RFC3339Nano)
	fmt.Printf("[%s] %s\n", currentTime, message)

	for i:= 0; i < len(message) ; i++ {
		if i == 0 {
			fmt.Printf("[%s] ", currentTime)
		}
		fmt.Print("-")
	}
	fmt.Println()
}