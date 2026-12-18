package main

import "fmt"

func main() {
	var name string = "Pranay"
	var age int = 18
	var marks float64 = 88.80
	const pi = 3.14

	fmt.Printf("Name = %s\n", name)
	fmt.Printf("Age = %d\n", age)
	fmt.Printf("Marks = %.2f\n", marks)
	fmt.Printf("PI = %.2f\n", pi)
}
