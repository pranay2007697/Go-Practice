package main

import "fmt"

func main() {
	a := []int{10, 20, 30, 40, 40, 05, 20}
	f := make(map[int]int)

	for _, value := range a {
		f[value]++
	}
	for _, value := range a {
		if f[value] == 1 {
			fmt.Println("unique elements are = ", value)
		}
	}
}
