package main

//Импорт нескольких пакетов
import (
	"fmt"
	"math"
)

func main() {
	var defaultFloat float32
	var defaultDouble float64 = 5.5

	fmt.Println("defaultfloat       = ", defaultFloat)
	fmt.Printf("defaultDouble (%T) = %f\n\n", defaultDouble, defaultDouble)

	fmt.Println("MAX float32        = ", math.MaxFloat32)
	fmt.Println("MIN float32        = ", math.SmallestNonzeroFloat32, "\n")

	fmt.Println("MAX float64        = ", math.MaxFloat64)
	fmt.Println("MIN float64        = ", math.SmallestNonzeroFloat64, "\n")

	// Завдання.
	// 1. Створіть змінні різних типів, використовуючи короткий запис та ініціалізацію за замовчуванням. Результат вивести в консоль

	// Ініціалізація за замовчуванням буде 0
	var anotherFloat32 float32

	// Короткий запис автоматично float64
	shortFloat := 12.34

	// Короткий запис для цілого числа int
	shortInt := 100

	fmt.Printf("Default float32: %v (Type: %T)\n", anotherFloat32, anotherFloat32)
	fmt.Printf("Short float: %v (Type: %T)\n", shortFloat, shortFloat)
	fmt.Printf("Short int: %v (Type: %T)\n", shortInt, shortInt)

}
