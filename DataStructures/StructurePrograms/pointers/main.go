package main

import "fmt"

type student struct {
	name string
	age  int
}

func main() {
	s := student{
		name: "Pranay",
		age:  19,
	}

	p := &s

	fmt.Println("Name of student : ", p.name)
	fmt.Println("Age of student : ", p.age)

}
