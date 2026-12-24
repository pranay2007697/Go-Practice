package main

import "fmt"

func main() {
	student := map[int]string{
		101: "pranay",
		102: "Rahul",
	}

	p := &student

	(*p)[103] = "xyz"
	fmt.Println("Before Update = ", (*p))
	(*p)[102] = "maxxx"
	fmt.Println("After update = ", (*p)[102])

	for _, value := range student {
		fmt.Println("Students Information Are = ", value)
	}
}
