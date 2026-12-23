package main

import "fmt"

func main() {
	student := make(map[int]string)

	id := 108
	name := "pranay"

	student[id] = name

	student[101] = "abc"
	fmt.Println("Result = ", student)
}
