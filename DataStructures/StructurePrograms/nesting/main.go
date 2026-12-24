package main

import "fmt"

type address struct {
	city    string
	pincode int
}

type student struct {
	name    string
	marks   int
	Address address
}

func main() {
	s := student{
		name:  "Pranay",
		marks: 88,
		Address: address{
			city:    "Chiplun",
			pincode: 415605,
		},
	}
	fmt.Println("Name of student : ", s.name)
	fmt.Println("Marks of Student : ", s.marks)
	fmt.Println("Address of Student : ")
	fmt.Print(s.Address.city)
	fmt.Println(s.Address.pincode)
}
