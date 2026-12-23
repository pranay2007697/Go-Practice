package main

import "fmt"

func add(p *[]int) {
	*p = append(*p, 02, 30, 40)
}

func main() {
	num := []int{10, 302, 900}

	add(&num)

	fmt.Println("Added elements are : ", num)
}
