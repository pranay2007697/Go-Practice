package main

import "fmt"

func main() {
	a := [2][2][2]int{
		{{1, 2}, {2, 5}},
		{{4, 5}, {7, 5}},
	}
	fmt.Println("Original array = ")
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			for k := 0; k < 2; k++ {
				fmt.Print(a[i][j][k], " ")
			}
			fmt.Println()
		}
		fmt.Println()
	}
	fmt.Println("Reversed Array = ")
	for i := 1; i >= 0; i-- {
		for j := 1; j >= 0; j-- {
			for k := 1; k >= 0; k-- {
				fmt.Print(a[i][j][k], " ")
			}
			fmt.Println()
		}
		fmt.Println()
	}
}
