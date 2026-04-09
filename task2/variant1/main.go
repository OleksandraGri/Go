package main

import (
	"fmt"
	"strconv"

	"github.com/andlabs/ui"
	_ "github.com/andlabs/ui/winmanifest"
)

// Daily prices in USD per person: [country][season]
// Countries: 0=Болгарія, 1=Німеччина, 2=Польща
// Seasons:   0=Літо, 1=Зима
var dailyPrices = [3][2]float64{
	{100.0, 150.0}, // Bulgaria
	{160.0, 200.0}, // Germany
	{120.0, 180.0}, // Poland
}

const (
	guidePricePerDay = 50.0 // USD per day (for all tickets together)
	luxMarkup        = 0.20 // 20% markup for luxury room
)

func calculateTourCost(days, tickets int, countryIdx, seasonIdx int, hasGuide, isLux bool) float64 {
	dailyPrice := dailyPrices[countryIdx][seasonIdx]
	total := dailyPrice * float64(days) * float64(tickets)
	if isLux {
		total *= (1.0 + luxMarkup)
	}
	if hasGuide {
		total += guidePricePerDay * float64(days)
	}
	return total
}

var (
	mainWindow   *ui.Window
	daysEntry    *ui.Entry
	ticketsEntry *ui.Entry
	countryCombo *ui.Combobox
	seasonCombo  *ui.Combobox
	guideBox     *ui.Checkbox
	luxBox       *ui.Checkbox
	resultLabel  *ui.Label
)

func initGUI() {
	mainWindow = ui.NewWindow("Калькулятор туру", 450, 280, false)
	mainWindow.SetMargined(true)
	mainWindow.OnClosing(func(*ui.Window) bool {
		ui.Quit()
		return true
	})

	mainBox := ui.NewVerticalBox()
	mainBox.SetPadded(true)

	mainBox.Append(ui.NewLabel("Параметри туру"), false)

	daysRow := ui.NewHorizontalBox()
	daysRow.SetPadded(true)
	daysRow.Append(ui.NewLabel("Кількість днів:"), false)
	daysEntry = ui.NewEntry()
	daysEntry.SetText("7")
	daysRow.Append(daysEntry, true)
	mainBox.Append(daysRow, false)

	ticketsRow := ui.NewHorizontalBox()
	ticketsRow.SetPadded(true)
	ticketsRow.Append(ui.NewLabel("Кількість путівок:"), false)
	ticketsEntry = ui.NewEntry()
	ticketsEntry.SetText("2")
	ticketsRow.Append(ticketsEntry, true)
	mainBox.Append(ticketsRow, false)

	countryRow := ui.NewHorizontalBox()
	countryRow.SetPadded(true)
	countryRow.Append(ui.NewLabel("Країна:"), false)
	countryCombo = ui.NewCombobox()
	countryCombo.Append("Болгарія")
	countryCombo.Append("Німеччина")
	countryCombo.Append("Польща")
	countryCombo.SetSelected(0)
	countryRow.Append(countryCombo, true)
	mainBox.Append(countryRow, false)

	seasonRow := ui.NewHorizontalBox()
	seasonRow.SetPadded(true)
	seasonRow.Append(ui.NewLabel("Сезон:"), false)
	seasonCombo = ui.NewCombobox()
	seasonCombo.Append("Літо")
	seasonCombo.Append("Зима")
	seasonCombo.SetSelected(0)
	seasonRow.Append(seasonCombo, true)
	mainBox.Append(seasonRow, false)

	guideBox = ui.NewCheckbox("Індивідуальний гід ($50/день)")
	guideBox.SetChecked(false)
	mainBox.Append(guideBox, false)

	luxBox = ui.NewCheckbox("Номер люкс (+20%)")
	luxBox.SetChecked(false)
	mainBox.Append(luxBox, false)

	bottomRow := ui.NewHorizontalBox()
	bottomRow.SetPadded(true)
	resultLabel = ui.NewLabel("0.00 USD")
	bottomRow.Append(resultLabel, true)

	calcButton := ui.NewButton("Розрахувати")
	calcButton.OnClicked(func(*ui.Button) {
		days, err1 := strconv.Atoi(daysEntry.Text())
		tickets, err2 := strconv.Atoi(ticketsEntry.Text())
		if err1 != nil || err2 != nil || days <= 0 || tickets <= 0 {
			resultLabel.SetText("Помилка введення!")
			return
		}
		countryIdx := countryCombo.Selected()
		seasonIdx := seasonCombo.Selected()
		if countryIdx < 0 {
			countryIdx = 0
		}
		if seasonIdx < 0 {
			seasonIdx = 0
		}
		cost := calculateTourCost(days, tickets, countryIdx, seasonIdx, guideBox.Checked(), luxBox.Checked())
		resultLabel.SetText(fmt.Sprintf("%.2f USD", cost))
	})
	bottomRow.Append(calcButton, false)
	mainBox.Append(bottomRow, false)

	mainWindow.SetChild(mainBox)
	mainWindow.Show()
}

func main() {
	if err := ui.Main(initGUI); err != nil {
		panic(err)
	}
}
