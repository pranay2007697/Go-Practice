package main

import "fmt"

func removeElement(arr []int, index int) []int {
	return append(arr[:index], arr[index+1:]...)
}

func main() {
	numbers := []int{10, 20, 30, 40, 50}

	fmt.Println("Original Array:", numbers)

	numbers = removeElement(numbers, 2)

	fmt.Println("After Removing:", numbers)
}
