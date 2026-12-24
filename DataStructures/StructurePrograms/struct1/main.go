package main

import "fmt"

type student struct {
	name  string
	marks float64
	age   int
}

func main() {
	s := student{
		name:  "Pranay",
		marks: 88.80,
		age:   18,
	}

	fmt.Println("Name of student : ", s.name)
	fmt.Println("Marks obtained by student : ", s.marks)
	fmt.Println("Age of student : ", s.age)
}
