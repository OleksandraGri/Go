package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

type Company struct {
	Name     string
	Position string
	Salary   float64
}

type Worker struct {
	Name      string
	Year      int
	Month     int
	WorkPlace Company
}

func NewCompany(name, position string, salary float64) Company {
	return Company{Name: name, Position: position, Salary: salary}
}

func NewWorker(name string, year, month int, workPlace Company) Worker {
	return Worker{Name: name, Year: year, Month: month, WorkPlace: workPlace}
}

func (w *Worker) SetName(name string) { w.Name = name }
func (w Worker) GetName() string      { return w.Name }

func (w Worker) GetWorkerPosition() string {
	return w.WorkPlace.Position
}

func (w Worker) GetWorkExperience() int {
	now := time.Now()
	totalMonths := (now.Year()-w.Year)*12 + int(now.Month()) - w.Month
	if totalMonths < 0 {
		return 0
	}
	return totalMonths
}

func (w Worker) GetTotalMoney() float64 {
	return float64(w.GetWorkExperience()) * w.WorkPlace.Salary
}

// Функції для роботи з масивом
func ReadWorkersArray() []Worker {
	var n int
	fmt.Print("Введіть кількість працівників: ")
	fmt.Scanln(&n)

	scanner := bufio.NewScanner(os.Stdin)
	workers := make([]Worker, n)

	for i := 0; i < n; i++ {
		fmt.Printf("\nПрацівник %d:\n", i+1)

		fmt.Print("Прізвище та ініціали: ")
		scanner.Scan()
		name := scanner.Text()

		var year, month int
		fmt.Print("Рік початку роботи: ")
		fmt.Scanln(&year)
		fmt.Print("Місяць початку роботи (1-12): ")
		fmt.Scanln(&month)

		fmt.Print("Назва компанії: ")
		scanner.Scan()
		compName := scanner.Text()

		fmt.Print("Посада: ")
		scanner.Scan()
		pos := scanner.Text()

		var salary float64
		fmt.Print("Зарплата: ")
		fmt.Scanln(&salary)

		comp := NewCompany(compName, pos, salary)
		workers[i] = NewWorker(name, year, month, comp)
	}
	return workers
}

func PrintWorker(w Worker) {
	fmt.Printf("Працівник: %-15s | Досвід: %d міс. | Посада: %-10s | Зароблено: %.2f\n",
		w.Name, w.GetWorkExperience(), w.GetWorkerPosition(), w.GetTotalMoney())
}

func PrintWorkers(workers []Worker) {
	fmt.Println("\n--- Список працівників ---")
	for _, w := range workers {
		PrintWorker(w)
	}
}

func GetWorkersInfo(workers []Worker) (max float64, min float64) {
	if len(workers) == 0 {
		return 0, 0
	}
	max = workers[0].WorkPlace.Salary
	min = workers[0].WorkPlace.Salary

	for _, w := range workers {
		if w.WorkPlace.Salary > max {
			max = w.WorkPlace.Salary
		}
		if w.WorkPlace.Salary < min {
			min = w.WorkPlace.Salary
		}
	}
	return
}

func main() {
	workers := ReadWorkersArray()
	PrintWorkers(workers)

	maxS, minS := GetWorkersInfo(workers)
	fmt.Printf("\nНайбільша зарплата: %.2f\n", maxS)
	fmt.Printf("Найменша зарплата: %.2f\n", minS)
}
