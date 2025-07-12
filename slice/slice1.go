// https://github.com/akilans/golang-mini-projects/blob/main/03-web-monitor/main.go
package main

import (
	"fmt"
	"net/http"
	"time"
)

func main()  {
	var websitesToCheck = map[string]int {
		"https://facebook.com": http.StatusOK,
		"https://google.com.hk": http.StatusOK,
		"https://x.com": http.StatusOK,
	}

	type webStatus struct {
		web string
		status string
		lastCheckTime time.Time
	}

	var webStatusSlice []webStatus
	webStatusSlice = append(webStatusSlice, webStatus{"example.apple.com", "up", time.Now()})
	webStatusSlice = append(webStatusSlice, webStatus{"example.tlsa.org", "down", time.Now()})
	webStatusSlice = append(webStatusSlice, webStatus{"example.net", "up", time.Now()})

	logWithSpliter("Web Status Information")

	// 计算最长的 web 和 status 字段长度用于对齐
	maxWebLen := 0
	maxStatusLen := 0
	for _, ws := range webStatusSlice {
		if len(ws.web) > maxWebLen {
			maxWebLen = len(ws.web)
		}
		if len(ws.status) > maxStatusLen {
			maxStatusLen = len(ws.status)
		}
	}

	// 打印表头
	fmt.Printf("%-*s  %-*s  %s\n", maxWebLen, "Web", maxStatusLen, "Status", "Last Check")
	fmt.Printf("%s  %s  %s\n", 
		string(make([]byte, maxWebLen)), 
		string(make([]byte, maxStatusLen)), 
		"-------------------------")

	// 打印每一行
	for _, ws := range webStatusSlice {
		fmt.Printf("%-*s  %-*s  %s\n", maxWebLen, ws.web, maxStatusLen, ws.status, ws.lastCheckTime.Format(time.RFC3339))
	}

	logWithSpliter("Starting infinite loop to track the website status...")
	webStatusSliceDown := []webStatus{}
	var checkInterval = 10 * time.Second

	for  {
		logWithSpliter("Checking website status...")
		for web, expectedStatusCode := range websitesToCheck {
			res, err := http.Get(web)
			if err != nil {
				logWithSpliter(fmt.Sprintf("Error checking %s: %v", web, err))
				continue
			}

			if res.StatusCode != expectedStatusCode {
				logWithSpliter(fmt.Sprintf("Website %s is down, expected status code %d but got %d", web, http.StatusOK, res.StatusCode))
				webStatusSliceDown = append(webStatusSliceDown, webStatus{web: web, status: "down", lastCheckTime: time.Now()})
			} else {
				log(fmt.Sprintf("Website %s is up", web))
			}
			res.Body.Close()
		}

		if len(webStatusSliceDown) == 0 {
			log("No websites are down currently.")
			time.Sleep(checkInterval)
			continue
		} 
		log("All checking completed. Pausing for a while " + checkInterval.String() + " before next check...")
		time.Sleep(checkInterval)
	}
	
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

func log(message string) {
	currentTime := time.Now().Format(time.RFC3339Nano)
	fmt.Printf("[%s] %s\n", currentTime, message)
}