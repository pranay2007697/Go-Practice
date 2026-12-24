package main

import (
	"encoding/json"
	"fmt"
)

type Student struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Marks int    `json:"marks"`
}

func main() {
	s := Student{"Pranay", 18, -88}

	data, _ := json.Marshal(s)

	fmt.Println(string(data))
}
