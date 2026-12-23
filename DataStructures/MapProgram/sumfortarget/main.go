package main

import "fmt"

func main() {
	a := []int{10, 20, 4, 5, 5, 4, 11}
	target := 9

	seen := make(map[int]bool)

	for _, value := range a {
		r := target - value
	}
	if seen[r] {
		fmt.Println(r, value)
		return
	}
	seen[value] = true
}
