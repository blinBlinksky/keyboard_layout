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

func drawKeys(keys <-chan finger) {

	a := app.New()
	w := a.NewWindow("w")

	//draw two squares depend on map keys change their color from white to black

	rec1 := canvas.NewRectangle(color.White)
	rec1.Resize(fyne.NewSize(50, 50))
	rec2 := canvas.NewRectangle(color.White)
	rec2.Resize(fyne.NewSize(50, 50))
	rec3 := canvas.NewRectangle(color.White)
	rec3.Resize(fyne.NewSize(50, 50))

	box := container.NewHBox(rec1, rec2, rec3)
	w.SetContent(box)

	km := make(map[rune]*canvas.Rectangle)
	km['q'] = rec1
	km['w'] = rec2
	km['r'] = rec3

	uncolor := make(chan finger)

	go func() {
		ticker := time.NewTicker(50 * time.Millisecond)
		defer ticker.Stop()

		for fing := range keys {
			if pressed, ok := km[fing.char]; ok {
				fyne.Do(func() {
					pressed.FillColor = color.RGBA{255, 255, 255, 1}
				})

			}

		}
	}()

	go func() {
		for range uncolor {
			//yet
			time.Sleep(50 * time.Millisecond)

			fin := <-uncolor

			char := fin.char
			but := km[char]
			fyne.Do(func() {
				but.FillColor = color.RGBA{255, 255, 255, 1}
			})
		}
	}()

	w.Resize(fyne.NewSize(350, 500))
	w.ShowAndRun()
}
