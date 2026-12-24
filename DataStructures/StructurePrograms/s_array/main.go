package main

import "fmt"

type student struct {
	name string
	age  int
}

func main() {
	var s [3]student

	for i := 0; i < 3; i++ {
		fmt.Println("Enter Name of student : ")
		fmt.Scan(&s[i].name)

		fmt.Println("Enter Age : ")
		fmt.Scan(&s[i].age)
	}

	fmt.Println("______Details Of  Student_______")

	for i := 0; i < 3; i++ {
		fmt.Println("Name of student = ", s[i].name)
		fmt.Println("Age of student = ", s[i].age)
	}

}
