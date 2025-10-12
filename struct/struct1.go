package main

import (
	"fmt"
)


type Person struct {
	Name string
	Age int
}

func changeAge(p Person, newAge int) {

	fmt.Println("Changing age of", p.Name, "from", p.Age, "to", newAge)
	p.Age = newAge
	fmt.Println("New age of", p.Name, "is", p.Age)
}

func (p Person) String() string {
	return fmt.Sprintf("Name: %s, Age: %d", p.Name, p.Age)
}

func (p *Person) SetAge(newAge int) {
	fmt.Println("Setting age of", p.Name, "to", newAge)
	p.Age = newAge
	fmt.Println("New age of", p.Name, "is", p.Age)
}

func changeAgePointer(p *Person, newAge int) {
	fmt.Println("Changing age of", p.Name, "from", p.Age, "to", newAge)
	p.Age = newAge
	fmt.Println("New age of", p.Name, "is", p.Age)
}

func main() {
	person := Person {
		Name: "Alice",
		Age:  30,
	}
	
	fmt.Println("--- Before ---")
	fmt.Println("Person Name:", person.Name)
	fmt.Println("Person Age:", person.Age)
	changeAge(person, 35)

	fmt.Println("--- After ---")
	fmt.Println("Person Age:", person.Age)

	fmt.Println("-------------------------------")
	fmt.Println("--- change age with pointer ---")
	fmt.Println("--- Before ---")
	fmt.Println(person)
	changeAgePointer(&person, 40)

	fmt.Println("--- After ---")
	fmt.Println(person)


}