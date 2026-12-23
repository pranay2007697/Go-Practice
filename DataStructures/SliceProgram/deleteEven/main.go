package main

import "fmt"

func main() {
	a := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	b := a[:0]

	for _, value := range a {
		if value%2 != 0 {
			b = append(b, value)
		}
	}
	fmt.Println("After even removed = ", b)
}
