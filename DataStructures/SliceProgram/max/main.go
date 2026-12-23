package main

import "fmt"

func main() {
	n := []int{10, 30, 40, 80, 20}

	max := n[0]

	for i := 1; i < len(n); i++ {
		if max < n[i] {
			max = n[i]
		}
	}
	fmt.Println("Maximum = ", max)
}
