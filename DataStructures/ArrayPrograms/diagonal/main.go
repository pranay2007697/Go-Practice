package main

import "fmt"

func main() {
	var a [3][3]int

	fmt.Println("Enter Array elements = ")
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			fmt.Scan(&a[i])
		}
	}
	primary := 0
	secondary := 0

	for i := 0; i < 3; i++ {
		primary += a[i][i]
		secondary += a[i][2-i]
	}
	fmt.Println("Result is = ")
	for i := 0; i < 3; i++ {
		fmt.Println(a[i])
	}

}
