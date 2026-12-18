package main

import "fmt"

func main() {
	var a, b int
	var op string

	fmt.Println("Enter first number :")
	fmt.Scan(&a)
	fmt.Printf("Enter Second Number :")
	fmt.Scan(&b)

	fmt.Printf("Enter Your Opreator (+ , - , x , /) :")
	fmt.Scan(&op)

	switch op {
	case "+":
		fmt.Printf("Addition is = %d", a+b)

	case "-":
		fmt.Printf("Substraction is = %d", a-b)
	case "x":
		fmt.Printf("MUltiplication is = %d", a*b)

	case "/":
		if b != 0 {
			fmt.Println("Divisiion is = ", a/b)

		} else {
			fmt.Println("null error")
		}

	default:
		fmt.Println("Invalid opreator")

	}
}
