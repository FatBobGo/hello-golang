package main

import (
	"fmt"
	"strconv"
	"log"

	"github.com/gobuffalo/flect"
	"github.com/satori/go.uuid"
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

func uuidDemo() {
	fmt.Println("*** uuid demo ***")
	// Creating UUID Version 4
	u1 := uuid.NewV4()
	fmt.Printf("UUIDv4: %s\n", u1)	
	log.Printf("UUIDv4: %s\n", u1)
}

func runeDemo() {
	fmt.Println("*** rune demo ***")
	r := 'a'
	fmt.Printf("rune: %c, %d, hex(%X)\n", r, r, r)
	fmt.Printf("rune: %c, %d, %X, %v, %T\n", '中', '中', '中','中', '中')
	fmt.Printf("rune: %c, %v, %T\n", r,r,r)

	str := "Hello, 世界"
	for i, s := range str {
		fmt.Printf("str[%d]: %c, utf8(%d), hex(%X), %T\n", i, s, s, s, s)
	}
	
}

func main()  {
	fmt.Println("main entry via cmd package")

	flectDemo()
	uuidDemo()
	runeDemo()
}
