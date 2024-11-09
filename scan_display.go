package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

var outputLabel *widget.Label

func CreateOutputDisplay() *fyne.Container {
	outputLabel = widget.NewLabel("Scan results will appear here.")
	return container.NewVBox(outputLabel)
}

func UpdateOutput(result string) {
	outputLabel.SetText(result)
}
