package main

import "fmt"

func main() {
	n := []int{10, -29, 30, 40, 37}

	c := 0

	for i := 0; i < len(n); i++ {
		if n[i] < 0 {
			c++
		}
	}
	fmt.Println("Negative Numbers = ", c)
}
