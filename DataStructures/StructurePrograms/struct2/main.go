package main

import "fmt"

type student struct {
	name  string
	age   int
	marks float64
}

func main() {
	s := student{
		name:  "Pranay",
		age:   18,
		marks: 88.40,
	}
	fmt.Println("Old Marks = ", s.marks)
	s.marks = 90 // Update and access
	fmt.Println("Updated Marks = ", s.marks)
}
