package main

import "fmt"

func main() {
	n := [5]int{10, 20, 40, 50, 30}

	largest := n[0]

	for i := 1; i < len(n); i++ {
		if n[i] > largest {

			largest = n[i]
		}
	}
	fmt.Println("Largest Number = ", largest)

}
