package main

import "fmt"

func main() {
	a := 10

	p := &a

	fmt.Println(a)
	*p = 20
	fmt.Println("after pointer = ", *p)
}
