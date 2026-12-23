package main

import "fmt"

func main() {
	n := [5]int{10, 40, 03, 90, 50}

	for i := 0; i < len(n)/2; i++ {
		temp := n[i]
		n[i] = n[len(n)-1-i]
		n[len(n)-1-i] = temp
	}
	fmt.Println("Reverse Array Is = ", n)
}
