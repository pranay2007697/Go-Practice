package main

import "fmt"

func main() {
	a := [2][3]int{{1, 2}, {2, 4, 6}}
	var transpose [3][2]int

	for i := 0; i < 2; i++ {
		for j := 0; j < 3; j++ {
			transpose[j][i] = a[i][j]
		}
	}
	fmt.Println("Transpose is = ")
	for i := 0; i < 3; i++ {
		for j := 0; j < 2; j++ {
			fmt.Print(transpose[i][j], " ")
		}
		fmt.Println()
	}

}
