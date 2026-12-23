package main

import "fmt"

func main() {
	a := 12345

	p := &a
	rev := 0

	for *p > 0 {
		rem := *p % 10
		rev = rev*10 + rem
		*p = *p / 10

	}
	fmt.Println("Reversed Number = ", rev)

}
