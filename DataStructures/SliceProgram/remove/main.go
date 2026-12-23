package main

import "fmt"

func main() {
	n := []int{10, 20, 40, 85, 90}

	a := append(n[:3], n[4:]...)
	fmt.Println(a)
}
