package main

import "fmt"

func main() {
	student := make(map[int]string)

	student[10] = "Pranay"
	student[5] = "abc"

	for key, value := range student {
		fmt.Println(key, ":", value)
	}

}
