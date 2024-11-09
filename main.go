package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

func main() {
	myApp := app.New()
	myApp.Settings().SetTheme(theme.DarkTheme())
	myWindow := myApp.NewWindow("NetScan PRO")
	myWindow.Resize(fyne.NewSize(1024, 768))

	//Create components
	commandList := CreateCommandList()
	optionsContainer := CreateOptionsContainer()
	ipInputField := CreateIPInputField()
	outputDisplay := CreateOutputDisplay()
	cliDisplay := CreateCLIDisplay()

	//Main layout containers
	commandSection := container.NewBorder(nil, ipInputField, nil, nil, commandList)
	rightSection := container.NewAppTabs(
		container.NewTabItem("Command", optionsContainer),
		container.NewTabItem("Output", outputDisplay),
		container.NewTabItem("CLI", cliDisplay),
	)

	mainLayout := container.NewHSplit(commandSection, rightSection)
	mainLayout.SetOffset(0.25)

	myWindow.SetContent(mainLayout)
	myWindow.CenterOnScreen()
	myWindow.ShowAndRun()
}
