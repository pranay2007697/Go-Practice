package main

import "fmt"

func main() {
	n := []int{10, 30, 05, 30}

	s := 0
	e := len(n) - 1

	for s < e {
		temp := n[s]
		n[s] = n[e]
		n[e] = temp
		s++
		e--
	}
	fmt.Println("Reversed Slice = ", n)
}
