package main

import (
	"fmt"
	"math"
)

func main() {
	const (
		a, c, K = 22695477, 1, 40000
		n       = 250
	)

	var x uint32 = 7 // X0
	nums := make([]int, K)
	sum, varSum := 0.0, 0.0
	counts := make(map[int]int)

	// 1. Генерую і рахую суму за один цикл
	for i := 0; i < K; i++ {
		x = a*x + c
		val := int(x % n)
		nums[i] = val
		sum += float64(val)
		counts[val]++
	}

	exp := sum / K

	// 2. Рахує дисперсію
	for _, v := range nums {
		varSum += math.Pow(float64(v)-exp, 2)
	}

	variance := varSum / K

	// Вивід результатів
	fmt.Printf("Мат. сподівання(X): %.2f\nДисперсія(X): %.2f\nСередньоквадратичне відхилення(X): %.2f\n", exp, variance, math.Sqrt(variance))

	// Приклад ймовірності для числа 0
	fmt.Printf("Статична ймовірність(0): %.5f\n", float64(counts[0])/K)
}
