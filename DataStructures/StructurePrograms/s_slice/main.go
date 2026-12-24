package main

import "fmt"

type student struct {
	name  string
	marks int
}

func main() {
	var n int

	fmt.Println("Enter Number of students = ")
	fmt.Scan(&n)

	s := make([]student, n)

	for i := 0; i < n; i++ {
		fmt.Printf("Student %d\n", i+1)

		fmt.Println("Enter Name of student = ")
		fmt.Scan(&s[i].name)

		fmt.Println("Enter Marks = ")
		fmt.Scan(&s[i].marks)
	}

	for i := 0; i < n; i++ {
		fmt.Println(s[i])
	}
}
