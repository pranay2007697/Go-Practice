package main

import "fmt"

func main() {
	a := []int{10, 34, 2, 9, 45, 48, 47, 67, 39, 27}

	var even []int
	var odd []int
	for i := 0; i < len(a); i++ {
		if a[i]%2 == 0 {
			even = append(even, a[i])
		} else {
			odd = append(odd, a[i])
		}
	}
	fmt.Println("Even Numbers = ", even)
	fmt.Print("Odd Numbers = ", odd)
}
