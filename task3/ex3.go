package main

import "fmt"

func main() {
	// Ініціалізація змінних
	var userinit8 uint8 = 1
	var userinit16 uint16 = 2
	var userinit64 int64 = -3
	var userautoinit = -4 // Такий варіант ініціалізації також можливий

	fmt.Println("Values: ", userinit8, userinit16, userinit64, userautoinit, "\n")

	// Короткий запис оголошення змінної
	// тільки для нових змінних
	intVar := 10

	fmt.Printf("Value = %d Type = %T\n", intVar, intVar)

	// Завдання.
	// 1. Вивести типи всіх змінних

	fmt.Printf("Types: userinit8=%T, userinit16=%T, userinit64=%T, userautoinit=%T\n", userinit8, userinit16, userinit64, userautoinit)

	// 2. Присвоїти змінній intVar змінні userinit16 і userautoinit. Результат вивести в консоль.

	intVar = int(userinit16)
	fmt.Println("intVar after userinit16:", intVar)

	intVar = userautoinit // Тут типи однакові int, приведення не потрібно
	fmt.Println("intVar after userautoinit:", intVar)
}
