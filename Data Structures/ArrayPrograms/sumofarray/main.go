package main

import "fmt"

func main() {
	a := []int{10, 20, 30, 40, 50}
	sum := 0

	for _, value := range a {
		sum += value
	}
	fmt.Println(sum)

}
