package main

import (
	"fmt"
	"study.golang/hello-golang/bar"
	"study.golang/hello-golang/foo"
	bar2 "study.golang/hello-golang/foo/bar"
)

func main()  {
	fmt.Println("main entry via cmd package")
	foo.Foo()
	bar.Bar()
	// bar.Hello()
	bar2.Bar()
}
