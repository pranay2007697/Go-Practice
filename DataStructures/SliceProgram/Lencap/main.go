package main

import "fmt"

func main() {
	var a int
	var b int
	fmt.Println("Enter Length of slice = ")
	fmt.Scan(&a)
	fmt.Print("Enter Capacity = ")
	fmt.Scan(&b)

	c := make([]int, a)

	fmt.Print("Enter Elements = ")
	for i := 0; i < a; i++ {
		fmt.Scan(&c[i])
	}

	fmt.Println("Slice", c)
	fmt.Println("Length", len(c))
	fmt.Println("Capacity = ", cap(c))
}
