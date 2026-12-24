package main

import "fmt"

type student struct {
	name  string
	marks int
}

func main() {
	s := []student{
		{"Pranay", 89},
		{"abc", 67},
		{"wer", 68},
	}

	max := s[0]

	for i := 0; i < len(s); i++ {
		if s[i].marks > max.marks {
			max = s[i]
		}
	}
	fmt.Println("Name of student = ", max.name)
	fmt.Println("Maximum marks : ", max.marks)
}
