package bar

import "fmt"

func print_line(messages ...string) {
	if len(messages) == 0 {
		fmt.Println("--------------------------------------------------")
	} else {
		fmt.Println("--------------------------------------------------")
		for _, msg := range messages {
			fmt.Println(msg)
		}
		fmt.Println("--------------------------------------------------")
	}
}

func Hello() {

	print_line("Welcome to the Go programming language!", "Let's explore some basic features.")

	var message string = "This is a simple Go program."
	fmt.Println(message)

	const PI = 3.141592653589793
	fmt.Printf("The value of PI is approximately: %.4f\n", PI)
	const GREETING = "Hello"
	fmt.Print(GREETING, " World!\n")

	name := "Alice"
	age := 18
	fmt.Printf("Hello, my name is %s and I am %d years old.\n", name, age)

	var isActive bool = true
	if isActive {
		fmt.Println("The user is active.")
	} else {
		fmt.Println("The user is not active.")
	}

	// array is fixed size
	var numbers [5]int = [5]int{1, 2, 3, 4, 5}
	fmt.Println("Array of numbers:", numbers)

	var numbersArray [3]int
	numbersArray[0] = 10
	numbersArray[1] = 20
	numbersArray[2] = 30
	fmt.Println("Array of numbersArray:", numbersArray)

	colorsArray := [3]string{"red", "green", "blue"}
	fmt.Println("Array of colors:", colorsArray)

	// Slice is dynamic size
	// var nameSlice []string 
	var nameSlice []string = []string{"Alice", "Bob", "Charlie"}
	fmt.Println("Slice of names:", nameSlice)
	nameSlice = append(nameSlice, "David")
	fmt.Println("Slice after appending:", nameSlice)

	subNameSlice := nameSlice[1:3] // Slice from index 1 to 2 (start index is 0)
	fmt.Println("Sub-slice of names:", subNameSlice)

	// Interating over a slice
	for index, name := range nameSlice {
		fmt.Printf("Name at index %d: %s\n", index, name)
	}

	print_line("Map is a collection of key-value pairs.")
	// Map is a key-value pair
	var userMap map[string]int = map[string]int{
		"Alice": 25,
		"Bob":   30,
		"Charlie": 35,
	}
	fmt.Println("User map:", userMap)
	userMap["David"] = 40
	fmt.Println("User map after adding David:", userMap)
	for name, age := range userMap {
		fmt.Printf("User %s is %d years old.\n", name, age)
	}
	delete(userMap, "Charlie")
	fmt.Println("User map after deleting Charlie:", userMap)

	print_line()

	var userMap2 map[string]int
	userMap2 = make(map[string]int)
	userMap2["Eve"] = 28
	userMap2["Frank"] = 32
	fmt.Println("User map2:", userMap2)
	for name, age := range userMap2 {
		fmt.Printf("User %s is %d years old.\n", name, age)
	}
	fmt.Println("Eve's age:", userMap2["Eve"])

	// check if a key exists in the map
	if age, ok := userMap2["Apple"]; ok {
		fmt.Println("Apple's age:", age)
	} else {
		fmt.Println("Apple not found in userMap2.")
	}

}