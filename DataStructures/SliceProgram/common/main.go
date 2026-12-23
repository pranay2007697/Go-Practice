package main

import "fmt"

func main() {
	a := []int{10, 24, 35, 45, 56, 85}
	b := []int{23, 45, 46, 35, 24, 87}
	var result []int

	for i := 0; i < len(a); i++ {
		for j := 0; j < len(b); j++ {
			if a[i] == b[j] {
				result = append(result, a[i])
			}
	}
	fmt.Print("Common Elements Are = ", result)
}