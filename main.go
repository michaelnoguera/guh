package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	a.SetIcon(resourceGuhPng)

	w := a.NewWindow("Guh Software.exe") // i know it's not an exe but it's a meme
	w.Resize(fyne.NewSize(10, 10))       // will expand to fit content
	w.SetIcon(resourceGuhPng)

	// guh character with label in bottom right
	guhLabel := widget.NewLabel("Guh")
	guhLabel.Alignment = fyne.TextAlignCenter

	guhImg := canvas.NewImageFromResource(resourceGuhPng)
	guhImg.FillMode = canvas.ImageFillContain
	guhImg.SetMinSize(fyne.NewSize(180, 180))

	guhContent := container.New(
		layout.NewStackLayout(),
		guhLabel,
		guhImg,
	)

	// window content
	w.SetContent(
		container.NewBorder(
			/*top*/ nil,
			/*bottom*/ container.NewBorder(
				/*top*/ nil,
				/*bottom*/ nil,
				/*left*/ nil,
				/*right*/ guhContent,
				/*center*/ nil,
			),
			/*left*/ nil,
			/*right*/ nil,
			/*center*/ container.NewVBox(
				widget.NewLabel("Welcome to the Guh Software. The software is now ready to use."),
				widget.NewLabel("How to use:"+"\n"+
					"1. Open Guh software."+"\n"+
					"2. Look at Guh, for as long as you like."+"\n"+
					"3. Leave."),
			),
		),
	)

	w.ShowAndRun()
}
