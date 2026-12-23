package main

import "fmt"

func main() {
	a := []int{10, 30, 20, 49, 34, 85, 80, 100}

	for i := 0; i < len(a)-1; i++ {
		for j := 0; j < len(a)-i-1; j++ {
			if a[j] > a[j+1] {
				temp := a[j]
				a[j] = a[j+1]
				a[j+1] = temp
			}
		}
	}
	fmt.Println("Sorted Slice  = ", a)

}
