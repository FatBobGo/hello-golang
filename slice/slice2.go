package main

import (
	"fmt"
	"time"
)

// 定义 webStatus 结构体
type webStatus struct {
	web         string
	status      string
	lastFailure time.Time
}

func main() {
	// 示例 1: 使用 []webStatus{} 初始化一个空的 webStatus 切片
	// webStatusSlice 的类型是 []webStatus，值是一个空的切片
	webStatusSlice := []webStatus{}

	fmt.Printf("webStatusSlice 类型: %T\n", webStatusSlice) // 输出: []main.webStatus
	fmt.Printf("webStatusSlice 值: %v\n", webStatusSlice)   // 输出: []
	fmt.Printf("webStatusSlice 长度: %d\n", len(webStatusSlice)) // 输出: 0
	fmt.Printf("webStatusSlice 容量: %d\n", cap(webStatusSlice)) // 输出: 0
	fmt.Printf("webStatusSlice 是否为 nil: %t\n", webStatusSlice == nil) // 输出: false (重要!)

	fmt.Println("---")

	// 示例 2: 向空切片中添加元素
	webStatusSlice = append(webStatusSlice, webStatus{
		web:    "google.com",
		status: "up",
	})
	webStatusSlice = append(webStatusSlice, webStatus{
		web:         "example.com",
		status:      "down",
		lastFailure: time.Now(),
	})

	fmt.Printf("添加元素后 webStatusSlice 值: %v\n", webStatusSlice)
	fmt.Printf("添加元素后 webStatusSlice 长度: %d\n", len(webStatusSlice))
	fmt.Printf("添加元素后 webStatusSlice 容量: %d\n", cap(webStatusSlice))

	fmt.Println("---")

	// 示例 3: 对比 nil 切片
	var nilWebStatusSlice []webStatus
	fmt.Printf("nilWebStatusSlice 类型: %T\n", nilWebStatusSlice) // 输出: []main.webStatus
	fmt.Printf("nilWebStatusSlice 值: %v\n", nilWebStatusSlice)   // 输出: []
	fmt.Printf("nilWebStatusSlice 长度: %d\n", len(nilWebStatusSlice)) // 输出: 0
	fmt.Printf("nilWebStatusSlice 容量: %d\n", cap(nilWebStatusSlice)) // 输出: 0
	fmt.Printf("nilWebStatusSlice 是否为 nil: %t\n", nilWebStatusSlice == nil) // 输出: true (重要!)

	// nil 切片也可以直接 append
	nilWebStatusSlice = append(nilWebStatusSlice, webStatus{
		web:    "bing.com",
		status: "up",
	})
	fmt.Printf("向 nil 切片添加元素后 nilWebStatusSlice 值: %v\n", nilWebStatusSlice)
}
