package main

import (
	"fmt"
	"sort"
)

func main() {
	a := []int{10, 20, 40, 36, 5, 6}
	b := []int{38, 47, 48, 20, 47, 7}

	result := append(a, b...)

	sort.Ints(result)

	fmt.Println(result)
}
