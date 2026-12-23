package main

import "fmt"

func change(a *int) {
	*a = 100
}
func main() {
	b := 10
	change(&b)
	fmt.Println(b)
}
