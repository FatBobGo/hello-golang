package main

import (
	"fmt"
	"strconv"

	"github.com/gobuffalo/flect"
)

func flectDemo() {
	fmt.Println("*** flect demo ***")
	
	s := "hello Golang gobuffalo/flect"
	fmt.Println(flect.Pluralize(s))
	fmt.Println(flect.Singularize(s))
	fmt.Println(flect.Titleize(s))
	fmt.Println(flect.Camelize(s))
	fmt.Println(flect.Underscore(s))
	fmt.Println(flect.Dasherize(s))
	fmt.Println(flect.Humanize(s))
	fmt.Println("total length: " +flect.Ordinalize(strconv.Itoa(len(s))))
	fmt.Println(flect.Capitalize(s))
	fmt.Println(flect.Pascalize(s))
	fmt.Println()
}

func main()  {
	fmt.Println("main entry via cmd package")

	flectDemo()

}
