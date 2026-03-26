package main

import "fmt"

func main() {
	var first, second bool
	var third bool = true
	fourth := !third
	var fifth = true

	fmt.Println("first  = ", first)       // false
	fmt.Println("second = ", second)      // false
	fmt.Println("third  = ", third)       // true
	fmt.Println("fourth = ", fourth)      // false
	fmt.Println("fifth  = ", fifth, "\n") // true

	fmt.Println("!true  = ", !true)        // false
	fmt.Println("!false = ", !false, "\n") // true

	fmt.Println("true && true   = ", true && true)         // true
	fmt.Println("true && false  = ", true && false)        // false
	fmt.Println("false && false = ", false && false, "\n") // false

	fmt.Println("true || true   = ", true || true)         // true
	fmt.Println("true || false  = ", true || false)        // true
	fmt.Println("false || false = ", false || false, "\n") // false

	fmt.Println("2 < 3  = ", 2 < 3)        // true
	fmt.Println("2 > 3  = ", 2 > 3)        // false
	fmt.Println("3 < 3  = ", 3 < 3)        // false
	fmt.Println("3 <= 3 = ", 3 <= 3)       // true
	fmt.Println("3 > 3  = ", 3 > 3)        // false
	fmt.Println("3 >= 3 = ", 3 >= 3)       // true
	fmt.Println("2 == 3 = ", 2 == 3)       // false
	fmt.Println("3 == 3 = ", 3 == 3)       // true
	fmt.Println("2 != 3 = ", 2 != 3)       // true
	fmt.Println("3 != 3 = ", 3 != 3, "\n") // false

	// Завдання.
	// 1. Пояснити результати операцій

	// Логічні операції в Go працюють як проста перевірка умов, де результатом завжди є true або false.
	// Команда ! (НЕ) просто перевертає значення на протилежне, роблячи з правди брехню.
	// Оператор && (І) дуже суворий: він дає «правду» лише тоді, коли обидві частини виразу правильні одночасно.
	// Натомість || (АБО) більш гнучкий, адже йому достатньо, щоб хоча б одна сторона була правильною для загального позитивного результату.

	// Коли порівнюємо числа, оператори <, >, <=, >= працюють як у звичайній математиці, перевіряючи, чи одне число менше, більше або дорівнює іншому.
	// Подвійне дорівнює == використовується виключно для перевірки, чи ідентичні значення, а знак != навпаки підтверджує, що вони різні.
}
