package main

import "fmt"

func main() {
	a := []int{10, 20, 30, 40, 50}
	for index, value := range a {
		fmt.Println("value", value, "INdex", index)
	}
}
