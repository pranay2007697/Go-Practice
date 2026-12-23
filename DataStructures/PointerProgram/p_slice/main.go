package main

import "fmt"

func main() {
	a := []int{10, 20, 40, 30, 20, 80}
	p := &a
	max := (*p)[0]

	for i := 0; i < len(a); i++ {
		if (*p)[i] > max {
			max = (*p)[i]
		}
	}
	fmt.Println("Maximum number = ", max)
}
