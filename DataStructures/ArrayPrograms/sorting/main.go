package main

import "fmt"

func main() {
	n := [6]int{23, 13, 67, 60, 85, 97}

	for i := 0; i < len(n); i++ {
		for j := 0; j < len(n)-1-i; j++ {
			if n[j] > n[j+1] {
				temp := n[j]
				n[j] = n[j+1]
				n[j+1] = temp
			}

		}
	}
	fmt.Println("Sorted Array = ", n)
}
