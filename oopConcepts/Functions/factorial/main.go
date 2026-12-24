package main

import "fmt"

func factorial(n int) int {
	fact := 1

	for i := 1; i <= n; i++ {
		fact *= i
	}
	return fact
}

func main() {
	var n int

	fmt.Println("Enter a number : ")
	fmt.Scan(&n)

	if n < 0 {
		fmt.Println("zero value , no factorial ")
		return
	}

	fmt.Println("Factorial is : ", factorial(n))
}
