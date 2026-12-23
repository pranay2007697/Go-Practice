package main

import "fmt"

func main() {
	a := []int{10, 12, 23, 34, 23, 35, 24, 24, 10, 85}
	result := []int{}

	for i := 0; i < len(a); i++ {
		found := false

		for j := 0; j < len(result); j++ {
			if a[i] == result[j] {
				found = true
				break
			}
		}
		if found == false {
			result = append(result, a[i])
		}

	}
	fmt.Print("Without Duplicates = ", result)
}
