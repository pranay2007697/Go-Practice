package main

import "fmt"

type student struct {
	name  string
	age   int
	marks float32
}

func main() {
	var s student

	fmt.Println("Enter student name : ")
	fmt.Scan(&s.name)

	fmt.Println("enter Age : ")
	fmt.Scan(&s.age)

	fmt.Println("enter marks : ")
	fmt.Scan(&s.marks)

	fmt.Println("Name of students : ", s.name)
	fmt.Println("Age of student : ", s.age)
	fmt.Println("Marks of student : ", s.marks)

}
