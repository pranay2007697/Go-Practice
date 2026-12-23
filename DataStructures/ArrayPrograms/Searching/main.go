package main

import "fmt"

func main() {
	n := [5]int{10, 30, 40, 90, 88}

	s := 67

	for i := 1; i < len(n); i++ {
		if s == n[i] {
			fmt.Println("Element Found at index  = ", i, "--", n[i])
			break
		} else {
			fmt.Println("Element Not Found")
			break
		}
	}
}
