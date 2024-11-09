package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func CreateCLIDisplay() *fyne.Container {
	cliLabel := widget.NewLabel("Welcome to NetScan CLI!\n\nUse commands to start scanning.\nType 'help' for available commands.")
	asciiArt := widget.NewLabel(`
    _______  _______ 
   |   _   ||       |
   |  |_|  ||    ___|
   |       ||   |___ 
   |       ||    ___|
   |   _   ||   |___ 
   |__| |__||_______|`)

	return container.NewVBox(cliLabel, asciiArt)
}
