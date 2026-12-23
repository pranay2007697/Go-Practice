package main

import "fmt"

type student struct {
	name string
	age  int
}

func display(s student) {
	fmt.Println("Name = ", s.name)
	fmt.Println("Age = ", s.age)
}
func main() {
	s := student{
		name: "Pranay",
		age:  18,
	}
	fmt.Println(s)

}
