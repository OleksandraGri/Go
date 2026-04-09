package main

import (
	"fmt"
	"strconv"

	"github.com/andlabs/ui"
	_ "github.com/andlabs/ui/winmanifest"
)

var prices = [3][2]float64{
	{2.5, 3.0}, // Дерево: однокамерний, двокамерний
	{0.5, 1.0}, // Метал: однокамерний, двокамерний
	{1.5, 2.0}, // Металопластик: однокамерний, двокамерний
}

const windowsillPrice = 350.0 // гривні

func calculateCost(width, height float64, materialIdx, chamberIdx int, hasWindowsill bool) float64 {
	area := width * height
	pricePerCm2 := prices[materialIdx][chamberIdx]
	total := area * pricePerCm2
	if hasWindowsill {
		total += windowsillPrice
	}
	return total
}

var (
	mainWindow    *ui.Window
	widthEntry    *ui.Entry
	heightEntry   *ui.Entry
	materialCombo *ui.Combobox
	chamberCombo  *ui.Combobox
	windowsillBox *ui.Checkbox
	resultLabel   *ui.Label
)

func initGUI() {
	mainWindow = ui.NewWindow("Калькулятор склопакета", 420, 220, false)
	mainWindow.SetMargined(true)
	mainWindow.OnClosing(func(*ui.Window) bool {
		ui.Quit()
		return true
	})

	leftBox := ui.NewVerticalBox()
	leftBox.SetPadded(true)

	leftBox.Append(ui.NewLabel("Розмір вікна"), false)

	widthRow := ui.NewHorizontalBox()
	widthRow.SetPadded(true)
	widthRow.Append(ui.NewLabel("Ширина, см"), false)
	widthEntry = ui.NewEntry()
	widthEntry.SetText("130")
	widthRow.Append(widthEntry, true)
	leftBox.Append(widthRow, false)

	heightRow := ui.NewHorizontalBox()
	heightRow.SetPadded(true)
	heightRow.Append(ui.NewLabel("Висота, см"), false)
	heightEntry = ui.NewEntry()
	heightEntry.SetText("90")
	heightRow.Append(heightEntry, true)
	leftBox.Append(heightRow, false)

	materialRow := ui.NewHorizontalBox()
	materialRow.SetPadded(true)
	materialRow.Append(ui.NewLabel("Матеріал"), false)
	materialCombo = ui.NewCombobox()
	materialCombo.Append("Дерево")
	materialCombo.Append("Метал")
	materialCombo.Append("Металопластик")
	materialCombo.SetSelected(0)
	materialRow.Append(materialCombo, true)
	leftBox.Append(materialRow, false)

	resultLabel = ui.NewLabel("0.00 грн")
	leftBox.Append(resultLabel, false)

	rightBox := ui.NewVerticalBox()
	rightBox.SetPadded(true)

	rightBox.Append(ui.NewLabel("Склопакет"), false)

	chamberCombo = ui.NewCombobox()
	chamberCombo.Append("Однокамерний")
	chamberCombo.Append("Двокамерний")
	chamberCombo.SetSelected(0)
	rightBox.Append(chamberCombo, false)

	windowsillBox = ui.NewCheckbox("Підвіконня")
	windowsillBox.SetChecked(true)
	rightBox.Append(windowsillBox, false)

	calcButton := ui.NewButton("Розрахувати")
	calcButton.OnClicked(func(*ui.Button) {
		width, err1 := strconv.ParseFloat(widthEntry.Text(), 64)
		height, err2 := strconv.ParseFloat(heightEntry.Text(), 64)
		if err1 != nil || err2 != nil || width <= 0 || height <= 0 {
			resultLabel.SetText("Помилка введення!")
			return
		}
		matIdx := materialCombo.Selected()
		chamIdx := chamberCombo.Selected()
		if matIdx < 0 {
			matIdx = 0
		}
		if chamIdx < 0 {
			chamIdx = 0
		}
		cost := calculateCost(width, height, matIdx, chamIdx, windowsillBox.Checked())
		resultLabel.SetText(fmt.Sprintf("%.2f грн", cost))
	})
	rightBox.Append(calcButton, false)

	mainBox := ui.NewHorizontalBox()
	mainBox.SetPadded(true)
	mainBox.Append(leftBox, true)
	mainBox.Append(rightBox, true)

	mainWindow.SetChild(mainBox)
	mainWindow.Show()
}

func main() {
	if err := ui.Main(initGUI); err != nil {
		panic(err)
	}
}
