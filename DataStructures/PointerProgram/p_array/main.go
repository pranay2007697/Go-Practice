package main

import "fmt"

func main() {
	a := [3]int{10, 30, 40}

	p := &a

	for i := 0; i < len(a); i++ {
		fmt.Println((*p)[i])
	}
}
