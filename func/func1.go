package main
import "fmt"


const PI = 3.14


type person struct {
	name string
	age int
}

func modifiedStructFails(i int, s string, p person) {
	i = i * 2
	s = "hello"
	p.name = "ABC"
}

func modifiedMap(m map[int]string){
	m[2] = "two"
	m[3] = "three"
	delete(m,1)
}

func modifiedSlice(s []string){
	for k, v := range s {
		s[k] = v + "!"
	}
}


func printValue(a float64) {
	fmt.Println("Value:", a)
}

func main()  {
	var i int = 10
	var s string = "world"
	var p person = person{name: "John", age: 30}

	modifiedStructFails(i, s, p)

	println("i:", i)		 // Output: i: 10
	println("s:", s)         // Output: s: world
	println("p.name:", p.name) // Output: p.name: John
	
	var m map[int]string = map[int]string{
		1: "1",
		2:"2",
		3:"3",
	}
	modifiedMap(m)
	fmt.Println(m)

	var slice1 []string = []string{"apple", "banana", "cherry"}
	modifiedSlice(slice1)
	fmt.Println(slice1)

	printValue(PI)
}
