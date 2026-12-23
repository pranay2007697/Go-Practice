package main

import "fmt"

func main() {
	a := [3][3]int{
		{12, 1, 3}, {23, 45, 65}, {34, 2, 5},
	}

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			for k := i; k < 2; k++ {
				s := 0

				if k == i {
					s = j + 1
				}

				for l := s; l < 3; l++ {
					if a[i][j] > a[k][l] {

						temp := a[i][j]
						a[i][j] = a[k][l]
						a[k][l] = temp
					}
				}
			}
		}
	}
	fmt.Println("Result Is = ")
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			fmt.Print(a[i][j], " ")
		}
	}
}
