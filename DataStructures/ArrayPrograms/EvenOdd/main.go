package main

import "fmt"

func main() {
	n := [6]int{90, 34, 2, 56, 77, 86}

	even := 0
	odd := 0
	for i := 0; i < len(n); i++ {
		if n[i]%2 == 0 {
			even++
		} else {
			odd++
		}

	}
	fmt.Println("Even Number is = ", even)
	fmt.Println("Odd Number is = ", odd)
}
