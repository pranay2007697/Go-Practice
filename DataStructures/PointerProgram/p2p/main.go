package main

import "fmt"

func main() {
	n := 10

	ptr := &n
	ptr2 := &ptr
	fmt.Println("Original number ", n)
	fmt.Println("Address of number = ", ptr)
	fmt.Println("Address of pointer = ", ptr2)
}
