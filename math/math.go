package math

import "fmt"

func Min(a, b, c float64) float64 {
	m := a
	if b < m {
		m = b
	}
	if c < m {
		m = c
	}
	return m
}

func Average(a, b, c float64) float64 {
	return (a + b + c) / 3
}

func SolveLinear(a, b float64) (float64, error) {
	if a == 0 {
		return 0, fmt.Errorf("не може бути 0")
	}
	return -b / a, nil
}
