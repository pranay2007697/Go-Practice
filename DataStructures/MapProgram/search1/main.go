package main

import "fmt"

func main() {
	student := map[int]string{
		101: "pranay",
		102: "abc",
		103: "xyz",
	}
	fmt.Println("name of id 101 ", student[101])

	search := 101

	value, ok := student[search]

	if ok {
		fmt.Println(value)
	} else {
		fmt.Println("key not found")
	}
}
