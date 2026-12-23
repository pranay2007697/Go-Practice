package main

import "fmt"

func main() {
	a := []int{10, 20, 30, 56, 34, 4}
	b := make([]int, 6)

	copy(b, a)

	fmt.Println("Copied Slice = ", b)
}
