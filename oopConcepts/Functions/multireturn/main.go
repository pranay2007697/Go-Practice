package main

func opretions(a int, b int) (int, int, int, float64) {
	sum := a + b
	sub := a - b
	product := a * b
	div := 0.0

	if b != 0 {
		div := float64(a) / float64(b)
	}
	return sum, sub, product, div
}

func main() {
	a, b := 10, 20
	sum, product, sub, div := opretions(a, b)

}
