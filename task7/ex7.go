package main

import "fmt"

func main() {
	variable8 := int8(127)
	variable16 := int16(16383)

	fmt.Println("Приведення типів\n")

	fmt.Printf("variable8         = %-5d = %.16b\n", variable8, variable8)
	fmt.Printf("variable16        = %-5d = %.16b\n", variable16, variable16)
	fmt.Printf("uint16(variable8) = %-5d = %.16b\n", uint16(variable8), uint16(variable8))
	fmt.Printf("uint8(variable16) = %-5d = %.16b\n", uint8(variable16), uint8(variable16))

	// Завдання.
	// 1. Створіть 2 змінні різних типів. Виконайте арифметичні операції. Результат вивести в консоль

	var a int32 = 10
	var b int16 = 20

	// Приводимо b до типу int32, щоб додати їх
	sum := a + int32(b)
	diff := a - int32(b)
	mult := a * int32(b)
	div := a / int32(b)

	fmt.Printf("\nРезультати (a=%d, b=%d):\n", a, b)
	fmt.Printf("Сума: %d, Різниця: %d, Добуток: %d, Частка: %d\n", sum, diff, mult, div)
}
