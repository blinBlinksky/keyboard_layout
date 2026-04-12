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
	keys := func() <-chan string {
		keys := make(chan string)
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		go func() {
			for range 10 {
				keys <- time.Now().GoString()
				time.Sleep(1 * time.Second)
			}
			close(keys)
		}()
		return keys

	}()

	go func(ch <-chan string) {
		for data := range ch {
			fmt.Println("data from keys:", data)
		}
	}(keys)

	wg.Wait()
}

func old() {
	keys := make(chan string)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for {
			for t := range ticker.C {
				keys <- t.String()
			}
		}
	}()

	go func() {
		for data := range keys {
			fmt.Println("data from keys:", data)
		}
	}()

	wg.Wait()
}

func printKeys(keys <-chan string) {
	go func() {
		for data := range keys {
			fmt.Println(data)
		}
	}()

}

func getFingers() chan string {
	keys := make(chan string, 5)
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
		// нужно ли закрывать канал и зачем это делать ?

	}
}

func drawContent() {
	a := app.New()
	w := a.NewWindow("Hello")

	output := canvas.NewText(time.Now().Format(time.TimeOnly), color.NRGBA{G: 0xff, A: 0xff})
	output.TextStyle.Monospace = true
	output.TextSize = 32
	w.SetContent(output)

	go func() {
		ticker := time.NewTicker(time.Second)
		for range ticker.C {
			fyne.Do(func() {
				output.Text = time.Now().Format(time.TimeOnly)
				output.Refresh()
			})
		}
	}()
	w.ShowAndRun()
}
