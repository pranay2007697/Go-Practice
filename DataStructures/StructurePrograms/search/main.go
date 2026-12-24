package main

import "fmt"

type student struct {
	name string
	age  int
}

func main() {
	s := []student{
		{"Pranay", 12},
		{"asd", 13},
		{"acg", 23},
	}
	search := 13

	for i := 0; i < len(s); i++ {
		if search == s[i].age {
			fmt.Println("Name of the student = ", s[i].name)
		}
	}
}
