package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
)

func main() {
	changable := "str"

	changeContent(&changable)
	drawWindow(&changable)

}

func drawWindow(content *string) {

	a := app.New()
	w := a.NewWindow("Hello World")

	w.SetContent(widget.NewLabel(*content))
	w.ShowAndRun()
}

func changeContent(content *string) {

	ticker := time.NewTicker(1 * time.Second)
	done := make(chan bool)
	go func() {
		for {
			select {
			case t := <-ticker.C:
				fmt.Println(*content)
				*content += "."
				if t.Second()%3 == 0 {
					*content = ""
				}

			case <-done:
				return
			}
		}
	}()
}
