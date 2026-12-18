package main

import (
	"fmt"
	"strconv"
)

func main() {
	var num int
	var err error

	var a int = 64
	var b float64 = float64(a)

	var c float64 = 99.99
	var d int = int(c)

	var str string = "100"

	num, err = strconv.Atoi(str)

	if err != nil {
		fmt.Println("Conversion Failed")
		return
	}

	fmt.Println(num)
	fmt.Println(c)
	fmt.Println(d)
	fmt.Println(b)
	fmt.Println(a)
}
