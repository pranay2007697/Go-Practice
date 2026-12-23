package main

import "fmt"

type student struct {
	name  string
	age   int
	marks float64
}

func main() {
	var s student
	s.name = "Pranay"
	s.age = 19
	s.marks = 88.80
	fmt.Println("STUDENT DATA")
	fmt.Println("Name = ", s.name)
	fmt.Println("Age = ", s.age)
	fmt.Println("Marks = ", s.marks)

}
