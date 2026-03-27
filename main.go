package main

import (
	"fmt"
	"lab2/math"
)

func main() {
	fmt.Println("Min:", math.Min(1, 5, -2))
	fmt.Println("Avg:", math.Average(10, 20, 30))

	x, err := math.SolveLinear(2, -4) // 2x - 4 = 0
	if err == nil {
		fmt.Println("Корінь рівняння 2x - 4 = 0:", x)
	}
}
