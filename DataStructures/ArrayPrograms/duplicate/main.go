package main

import "fmt"

func main() {
	n := [6]int{10, 20, 50, 40, 90, 50}

	for i := 0; i < len(n); i++ {
		duplicate := false

		for j := 0; j < i; j++ {
			if n[i] == n[j] {
				duplicate = true
				break
			}
		}

		if duplicate {
			continue
		}

		for j := i + 1; j < len(n); j++ {
			if n[i] == n[j] {
				fmt.Println("Duplicate Element Found = ", n[i])
				break
			}
		}
	}
}
