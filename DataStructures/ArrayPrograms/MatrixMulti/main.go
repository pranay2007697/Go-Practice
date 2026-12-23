package main

import "fmt"

func main() {
	var a [2][2]int
	var b [2][2]int
	var result [2][2]int

	fmt.Printf("Enter First Matrix (Four elements) = ")
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			//fmt.Printf("Enter First Matrix (Four elements) = ")
			fmt.Scan(&a[i][j])

		}
	}
	fmt.Printf("Enter second Matrix (Four elements) = ")
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			//fmt.Printf("Enter second Matrix (Four elements) = ")
			fmt.Scan(&b[i][j])
		}
	}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			for k := 0; k < 2; k++ {
				result[i][j] += a[i][k] * b[k][j]
			}
		}
	}
	fmt.Println("Multiplication is = ")
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			fmt.Print(result[i][j], " ")
		}
		fmt.Println()
	}

}
