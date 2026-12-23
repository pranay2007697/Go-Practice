package main

import "fmt"

func main() {
	var n [5]int
	var u [5]int
	c := 0
	for i := 0; i < len(n); i++ {
		fmt.Println("Enter array elements = ")
		fmt.Scan(&n[i])
	}

	for i := 0; i < len(n); i++ {
		found := false

		for j := 0; j < c; j++ {
			if n[i] == u[j] {
				found = true
				break
			}

		}
		if !found {
			u[c] = n[i]
			c++
		}
		fmt.Println("Unique elemnets Are = ")

		for i := 0; i < c; i++ {
			fmt.Println(u[i], " ")
		}

	}
}
