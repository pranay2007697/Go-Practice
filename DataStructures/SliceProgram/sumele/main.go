package main

import "fmt"

func main() {
	n := []int{10, 20, 30, 40, 50}

	sum := 0

	for i := 0; i < len(n); i++ {
		sum += n[i]
	}
	fmt.Println("Sum is = ", sum)
}
