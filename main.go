package main

import (
	"fmt"
	"image/color"
	"os"
	"skeys/key"
	"skeys/screen"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
)

/*
TODO:
- include keys processing (not only chars)
- should be colored as long as pressed
- the app should work not only in terminal it should be overlayed
- most pressed key -> prometheyus
*/

const (
	EXIT_KEY = 3
)

func main() {
	keys := key.GetKeyEvents()
	drawKeys(keys)
}

func drawKeys(keys <-chan key.KeyEvent) {

	a := app.New()
	w := a.NewWindow("w")
	keyboardVisual, keyboard := screen.MakeHalfKeyboard()
	box := container.NewHBox(keyboardVisual)
	w.SetContent(box)

	processKeys(keys, keyboard)

	w.Resize(fyne.NewSize(350, 500))
	w.ShowAndRun()
}

func processKeys(keys <-chan key.KeyEvent, keyboard map[rune]screen.Key) {
	go func() {
		for event := range keys {

			button := key.MapKeyCodeToRune(event.KeyCode)

			if event.KeyChar == EXIT_KEY {
				os.Exit(0)
			}

			if pressed, ok := keyboard[button]; ok {
				fmt.Print("found:")
				if event.IsDown {
					fyne.Do(func() {
						pressed.Rect.FillColor = color.White
						pressed.Rect.Refresh()
					})
				} else {
					fyne.Do(func() {
						pressed.Rect.FillColor = color.Transparent
						pressed.Rect.Refresh()
					})
				}

			}
			fmt.Printf("KeyCode=%d, KeyChar=%d, Char=%q\n",
				event.KeyCode, event.KeyChar, event.KeyChar)
		}
	}()

}
