package main

import "fmt"

type student struct {
	name string
	age  int
}

func main() {
	s := []student{
		{"Pranay", 18},
		{"Abc", 12},
		{"asd", 24},
		{"wert", 13},
	}

	for i := 0; i < len(s); i++ {
		for j := 0; j < len(s)-1-i; j++ {
			if s[j].age > s[j+1].age {
				temp := s[j].age
				s[j].age = s[j+1].age
				s[j+1].age = temp
			}
		}
	}
	fmt.Println("After Sorting = ", s)
}
