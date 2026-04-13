package main

import (
	"fmt"
	"image/color"
	"os"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/eiannone/keyboard"
)

const (
	EXIT_KEY = 3
)

func main() {

	var wg sync.WaitGroup
	//drawKeys()
	wg.Add(1)
	keys := getFingersRune()
	drawKeys(keys)
	wg.Wait()

}

type finger struct {
	char rune
	key  keyboard.Key
}

func getFingersRune() <-chan finger {
	// нужно ли закрывать канал keys и зачем ?
	keys := make(chan finger)

	go func() {
		if err := keyboard.Open(); err != nil {
			panic(err)
		}
		defer keyboard.Close()

		for {
			char, key, err := keyboard.GetKey()
			if err != nil {
				panic(err)
			}
			if key == EXIT_KEY {
				os.Exit(0)
			}

			fmt.Println("char ", char, " key ", key)

			keys <- finger{char, key}
		}
	}()
	return keys
}
func getFingersString() <-chan string {
	// нужно ли закрывать канал keys и зачем ?
	keys := make(chan string)

	go func() {
		if err := keyboard.Open(); err != nil {
			panic(err)
		}
		defer keyboard.Close()

		for {
			char, key, err := keyboard.GetKey()
			if err != nil {
				panic(err)
			}
			if key == EXIT_KEY {
				os.Exit(0)
			}

			fmt.Println("char ", char, " key ", key)

			go func() {
				keys <- fmt.Sprintln("char ", char, " key ", key)
			}()
		}
	}()
	return keys
}

func generate() <-chan string {
	keys := make(chan string)
	go func() {
		for range 10 {
			keys <- time.Now().Format(time.TimeOnly)
			time.Sleep(1 * time.Second)
		}
		close(keys)
	}()

	return keys
}

func printKeys(keys <-chan string) {
	for data := range keys {
		fmt.Println(data)
	}
}

func timerPrint(keys <-chan string) {
	ticker := time.NewTicker(500 * time.Microsecond)
	for range ticker.C {
		fmt.Println(<-keys)
	}
}

func drawContent(keys <-chan string) {
	a := app.New()
	w := a.NewWindow("Hello")

	output := canvas.NewText("", color.NRGBA{G: 0xff, A: 0xff})
	output.TextStyle.Monospace = true
	output.TextSize = 32
	w.SetContent(output)

	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		var currentText string

		for {
			select {
			case text, ok := <-keys:
				if !ok {
					return
				}
				currentText = text
			case <-ticker.C:
				if currentText != "" {
					fyne.Do(func() {
						output.Text = currentText
						output.Refresh()
					})
				}
			}
		}
	}()

	w.ShowAndRun()
}

func makeRectangleWithLabel(label string, width float32) *fyne.Container {
	rect := canvas.NewRectangle(color.White)
	rect.SetMinSize(fyne.NewSize(width, 50))
	rect.StrokeColor = color.Black
	rect.StrokeWidth = 1

	text := widget.NewLabel(label)
	text.Alignment = fyne.TextAlignCenter

	return container.NewMax(rect, container.NewCenter(text))
}

func makeRectangleForKey(char rune, width float32) Key {
	rect := canvas.NewRectangle(color.White)
	rect.SetMinSize(fyne.NewSize(width, 50))
	rect.StrokeColor = color.Black
	rect.StrokeWidth = 1

	label := widget.NewLabel(string(char))
	label.Alignment = fyne.TextAlignCenter

	return Key{container.NewMax(rect, container.NewCenter(label)), rect}
}

type Key struct {
	cont *fyne.Container
	rect *canvas.Rectangle
}

func makeKeyboardKeyBinding() map[rune]Key {
	normalWidth := float32(60)

	km := make(map[rune]Key)
	km['q'] = makeRectangleForKey('q', normalWidth)
	km['w'] = makeRectangleForKey('w', normalWidth)
	km['e'] = makeRectangleForKey('e', normalWidth)
	return km
}

func makeKeyboard() (*fyne.Container, map[rune]Key) {
	keyboard := makeKeyboardKeyBinding()

	row1 := container.NewHBox(
		keyboard['q'].cont, keyboard['w'].cont, keyboard['e'].cont,
	)

	content := container.NewVBox()
	content.Add(row1)
	return content, keyboard
}

func drawKeys(keys <-chan finger) {

	a := app.New()
	w := a.NewWindow("w")
	keyboardVisual, keyboard := makeKeyboard()
	box := container.NewHBox(keyboardVisual)
	w.SetContent(box)

	go func() {
		ticker := time.NewTicker(50 * time.Millisecond)
		defer ticker.Stop()

		for fing := range keys {
			if pressed, ok := keyboard[fing.char]; ok {
				fmt.Println("нашел :", pressed.rect)
				fyne.Do(func() {
					pressed.rect.FillColor = color.RGBA{155, 155, 155, 1}
					pressed.rect.Refresh()

					go func(r *canvas.Rectangle) {
						time.Sleep(50 * time.Millisecond)
						fyne.Do(func() {
							r.FillColor = color.White
							r.Refresh()
						})
					}(pressed.rect)
				})
			}
			fmt.Print(fing)

		}
	}()

	w.Resize(fyne.NewSize(350, 500))
	w.ShowAndRun()
}
