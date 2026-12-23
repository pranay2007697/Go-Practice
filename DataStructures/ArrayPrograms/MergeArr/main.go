package main

import "fmt"

func main() {
	var a [3]int
	var b [3]int
	var c [6]int

	fmt.Println("Enter first array elements = ")
	for i := 0; i < len(a); i++ {
		fmt.Scan(&a[i])
	}
	fmt.Println("Enter second array elements = ")
	for i := 0; i < len(b); i++ {
		fmt.Scan(&b[i])
	}
	for i := 0; i < len(a); i++ {
		c[i] = a[i]
	}
	for i := 0; i < len(b); i++ {
		c[i+len(a)] = b[i]
	}
	for i := 0; i < len(c); i++ {
		fmt.Print(c[i], " ")
	}
}
