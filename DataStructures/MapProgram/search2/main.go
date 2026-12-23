package main

import "fmt"

func main() {
	student := map[int]string{
		101: "Pranay",
		102: "abc",
		103: "xyz",
	}
	search := "abc"

	for key, value := range student {
		if search == value {
			fmt.Println("Value founnd = ", key)
			break
		} else {
			fmt.Println("Value not found ")
		}
	}
}
