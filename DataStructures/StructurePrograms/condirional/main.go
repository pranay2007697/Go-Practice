package main

import "fmt"

type student struct {
	name  string
	marks int
}

func main() {

	s1 := student{"Pranay", 18}
	s2 := student{"abc", 19}

	if s1.marks > s2.marks {
		fmt.Println("Student 1 has more marks = ", s1.marks)
	} else if s2.marks > s1.marks {
		fmt.Println("Student 2 has more marks")
	} else {
		fmt.Println("Both has equal marks ")
	}

}
