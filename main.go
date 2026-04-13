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
	"github.com/eiannone/keyboard"
)

const EXIT_KEY = 3

func main() {

	var wg sync.WaitGroup

	wg.Add(1)

	keys := getFingers()
	drawContent(keys)
	wg.Wait()
}

func getFingers() <-chan string {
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
