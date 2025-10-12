package main

import (
	"fmt"
	"study.golang/hello/bar"
	"study.golang/hello/foo"
	bar2 "study.golang/hello/foo/bar"
)

func main()  {
	fmt.Println("main entry via cmd package")
	foo.Foo()
	bar.Bar()
	// bar.Hello()
	bar2.Bar()
}
