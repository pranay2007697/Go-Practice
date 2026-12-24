package main

import "fmt"

func main() {
	student := map[string]int{
		"pranay": 88,
		"abc":    97,
		"asd":    45,
	}

	p := &student
	max := -1
	marks := ""

	for name, value := range *p {
		if value > max {
			max = value
			marks = name

		}
	}
	fmt.Println("Highest marks = ", max)
	fmt.Println("student name = ", marks)
}
