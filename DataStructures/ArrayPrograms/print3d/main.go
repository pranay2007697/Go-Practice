package main

import "fmt"

func main() {
	var a [3][3][3]int

	fmt.Printf("Enter Array = ")
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			for k := 0; k < 3; k++ {
				fmt.Scan(&a[i][j][k])
			}
		}
	}
	fmt.Printf("Result = ")
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			for k := 0; k < 3; k++ {
				fmt.Print(a[i][j][k])
			}
		}
	}
}
