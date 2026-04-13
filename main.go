package main

import (
	"fmt"
	"image/color"
	"skeys/key"
	"skeys/screen"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

const (
	EXIT_KEY = 3
)

func main() {
	keys := key.GetFingersChan(EXIT_KEY)
	drawKeys(keys)
}

func drawKeys(keys <-chan key.Finger) {

	a := app.New()
	w := a.NewWindow("w")
	keyboardVisual, keyboard := screen.MakeKeyboard()
	box := container.NewHBox(keyboardVisual)
	w.SetContent(box)

	go func() {
		ticker := time.NewTicker(50 * time.Millisecond)
		defer ticker.Stop()

		for fing := range keys {
			if pressed, ok := keyboard[fing.Char]; ok {
				fyne.Do(func() {
					pressed.Rect.FillColor = color.White
					pressed.Rect.Refresh()

					go func(r *canvas.Rectangle) {
						time.Sleep(50 * time.Millisecond)
						fyne.Do(func() {
							r.FillColor = color.Black
							r.Refresh()
						})
					}(pressed.Rect)
				})
			}
			fmt.Print(fing)

		}
	}()

	w.Resize(fyne.NewSize(350, 500))
	w.ShowAndRun()
}
