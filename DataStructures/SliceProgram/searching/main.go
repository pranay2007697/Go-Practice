package main

import "fmt"

func main() {
	a := []int{10, 20, 30, 40, 50}
	search := 20

	for i := 0; i < len(a); i++ {
		if a[i] == search {
			fmt.Println("Element Found at index = ", i)
			break
		} else {
			fmt.Println("Element Not found ")
		}
	}

}
