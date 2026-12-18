package main

import "fmt"

// Interface
type Sorter interface {
	Sort()
}

// Structure
type BubbleSort struct {
	Numbers []int
}

// Function to perform Bubble Sort
func (b *BubbleSort) Sort() {
	n := len(b.Numbers)

	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {

			if b.Numbers[j] > b.Numbers[j+1] {
				// Swapping elements
				b.Numbers[j], b.Numbers[j+1] =
					b.Numbers[j+1], b.Numbers[j]
			}
		}
	}
}

// Function to display array
func display(s Sorter) {
	s.Sort()
	fmt.Println("Sorted Array:", s.(*BubbleSort).Numbers)
}

func main() {

	// Creating structure object
	b := BubbleSort{
		Numbers: []int{64, 34, 25, 12, 22, 11, 90},
	}

	fmt.Println("Original Array:", b.Numbers)

	// Calling function using interface
	display(&b)
}
