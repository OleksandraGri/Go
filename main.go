package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Client struct {
	Name     string
	Surname  string
	Acc      string
	Balance  float64
	IsCredit bool
}

type Bank struct {
	Name    string
	Money   float64
	Clients []*Client
	mu      sync.Mutex
}

func (b *Bank) StartBot(c *Client, wg *sync.WaitGroup) {
	defer wg.Done()
	action := "зняв"
	if c.IsCredit {
		action = "сплатив"
	}

	for c.Balance > 0 {
		time.Sleep(1 * time.Second)
		b.mu.Lock()

		amount := rand.Float64() * 300
		if amount > c.Balance {
			amount = c.Balance
		}

		if c.IsCredit {
			c.Balance -= amount
			b.Money += amount
			fmt.Printf(" > %s %s %.2f. Залишок кредиту: %.2f\n", c.Surname, action, amount, c.Balance)
		} else {
			if b.Money >= amount {
				c.Balance -= amount
				b.Money -= amount
				fmt.Printf(" < %s %s %.2f. Залишок депозиту: %.2f\n", c.Surname, action, amount, c.Balance)
			}
		}
		b.mu.Unlock()
	}
	fmt.Printf("\n[Клієнт %s] Роботу завершено.\n", c.Surname)
}

func main() {
	var bank *Bank
	var wg sync.WaitGroup

	for {
		fmt.Println("\n-- ГОЛОВНЕ МЕНЮ --")
		fmt.Println("1. Створити банк")
		fmt.Println("2. Додати клієнта (Кредит)")
		fmt.Println("3. Додати клієнта (Депозит)")
		fmt.Println("4. Запустити всіх ботів")
		fmt.Println("5. Стан банку та клієнтів")
		fmt.Println("6. Вихід")
		fmt.Print("Вибір: ")

		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			var name string
			var money float64
			fmt.Print("Назва банку: ")
			fmt.Scanln(&name)
			fmt.Print("Капітал: ")
			fmt.Scanln(&money)
			bank = &Bank{Name: name, Money: money}
			fmt.Println("Банк створено!")

		case 2, 3:
			if bank == nil {
				fmt.Println("Помилка: Спочатку створіть банк!")
				continue
			}
			var n, s, acc string
			var val float64
			fmt.Print("Ім'я: ")
			fmt.Scanln(&n)
			fmt.Print("Прізвище: ")
			fmt.Scanln(&s)
			fmt.Print("Рахунок: ")
			fmt.Scanln(&acc)
			fmt.Print("Сума: ")
			fmt.Scanln(&val)

			isCredit := (choice == 2)
			bank.Clients = append(bank.Clients, &Client{n, s, acc, val, isCredit})
			fmt.Println("Клієнта додано.")

		case 4:
			if bank == nil || len(bank.Clients) == 0 {
				fmt.Println("Нікого запускати!")
				continue
			}
			fmt.Println("-- СИМУЛЯЦІЯ ПРАЦЮЄ --")
			for _, c := range bank.Clients {
				if c.Balance > 0 {
					wg.Add(1)
					go bank.StartBot(c, &wg)
				}
			}
			wg.Wait()
			fmt.Println("-- ВСІ БОТИ ЗАКІНЧИЛИ РОБОТУ --")

		case 5:
			if bank == nil {
				fmt.Println("Банк не створено.")
				continue
			}
			fmt.Printf("\nБанк: %s | Капітал: %.2f\n", bank.Name, bank.Money)
			for _, c := range bank.Clients {
				typeStr := "Депозит"
				if c.IsCredit {
					typeStr = "Кредит"
				}
				fmt.Printf("- %s %s: %.2f (%s)\n", c.Name, c.Surname, c.Balance, typeStr)
			}

		case 6:
			return
		}
	}
}
