package main

import "fmt"

type rectangle struct {
	length  int
	breadth int
}

func calculate(r rectangle) int {
	return r.length * r.breadth
}

func main() {

	r := rectangle{10, 5}

	fmt.Println("Length is : ", r.length)
	fmt.Println("Breadth is : ", r.breadth)
	fmt.Println("Result is = ", calculate(r))

}
