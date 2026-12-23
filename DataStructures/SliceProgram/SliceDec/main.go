package main

import "fmt"

func main() {
	n := []int{10, 20, 30, 40, 50}

	fmt.Println("Slice Elements Are = ")
	for i := 0; i < len(n); i++ {
		fmt.Println(n[i])
	}

}
