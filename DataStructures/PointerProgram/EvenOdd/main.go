package main

import "fmt"

func main() {

	var a int
	fmt.Println("enter number = ")
	fmt.Scan(&a)

	p := &a
	if *p%2 == 0 {
		fmt.Println("Even Number")
	} else {
		fmt.Println("Odd number")
	}
}
