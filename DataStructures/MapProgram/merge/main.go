package main

import "fmt"

func main() {
	map1 := map[int]string{
		101: "pranay",
		102: "abc",
	}
	map2 := map[int]string{
		104: "xyz",
		105: "asd",
	}

	for key, value := range map2 {
		map1[key] = value
	}
	fmt.Println("Merged Map = ", map1)
}
