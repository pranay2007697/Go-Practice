package main

import "fmt"

func main() {
	var n int

	fmt.Println("Enter Size = ")
	fmt.Scan(&n)

	a := make([]int, n)

	fmt.Print("Enter Elements = ")
	for i := 0; i < len(a); i++ {
		fmt.Scan(&a[i])
	}
	fmt.Println("Slice Elemnts Are = ", a)
}
