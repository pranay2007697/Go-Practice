package main

import "fmt"

func main() {
	var marks int = 80

	fmt.Println("Program Started")
	fmt.Println("Marks:", marks)

	if marks == 80 {
		fmt.Println("Marks Passed")
	} else {
		fmt.Println("Marks Failed")
	}
}
