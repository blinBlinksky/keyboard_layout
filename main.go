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

func makeRectangleWithLabel(label string, width float32) Key {
	rect := canvas.NewRectangle(color.White)
	rect.SetMinSize(fyne.NewSize(width, 50))
	rect.StrokeColor = color.Black
	rect.StrokeWidth = 1

	text := widget.NewLabel(label)
	text.Alignment = fyne.TextAlignCenter

	return Key{container.NewMax(rect, container.NewCenter(text)), rect}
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
	wideWidth := float32(80)
	extraWideWidth := float32(100)
	spaceWidth := float32(360)

	km := make(map[rune]Key)

	// Верхний ряд (цифры и символы)
	km['`'] = makeRectangleForKey('`', normalWidth)
	km['1'] = makeRectangleForKey('1', normalWidth)
	km['2'] = makeRectangleForKey('2', normalWidth)
	km['3'] = makeRectangleForKey('3', normalWidth)
	km['4'] = makeRectangleForKey('4', normalWidth)
	km['5'] = makeRectangleForKey('5', normalWidth)
	km['6'] = makeRectangleForKey('6', normalWidth)
	km['7'] = makeRectangleForKey('7', normalWidth)
	km['8'] = makeRectangleForKey('8', normalWidth)
	km['9'] = makeRectangleForKey('9', normalWidth)
	km['0'] = makeRectangleForKey('0', normalWidth)
	km['-'] = makeRectangleForKey('-', normalWidth)
	km['='] = makeRectangleForKey('=', normalWidth)
	km['\\'] = makeRectangleForKey('\\', wideWidth)

	// Второй ряд (QWERTYUIOP)
	km['q'] = makeRectangleForKey('q', normalWidth)
	km['w'] = makeRectangleForKey('w', normalWidth)
	km['e'] = makeRectangleForKey('e', normalWidth)
	km['r'] = makeRectangleForKey('r', normalWidth)
	km['t'] = makeRectangleForKey('t', normalWidth)
	km['y'] = makeRectangleForKey('y', normalWidth)
	km['u'] = makeRectangleForKey('u', normalWidth)
	km['i'] = makeRectangleForKey('i', normalWidth)
	km['o'] = makeRectangleForKey('o', normalWidth)
	km['p'] = makeRectangleForKey('p', normalWidth)
	km['['] = makeRectangleForKey('[', normalWidth)
	km[']'] = makeRectangleForKey(']', normalWidth)

	// Третий ряд (ASDFGHJKL)
	km['a'] = makeRectangleForKey('a', normalWidth)
	km['s'] = makeRectangleForKey('s', normalWidth)
	km['d'] = makeRectangleForKey('d', normalWidth)
	km['f'] = makeRectangleForKey('f', normalWidth)
	km['g'] = makeRectangleForKey('g', normalWidth)
	km['h'] = makeRectangleForKey('h', normalWidth)
	km['j'] = makeRectangleForKey('j', normalWidth)
	km['k'] = makeRectangleForKey('k', normalWidth)
	km['l'] = makeRectangleForKey('l', normalWidth)
	km[';'] = makeRectangleForKey(';', normalWidth)
	km['\''] = makeRectangleForKey('\'', normalWidth)

	// Четвертый ряд (ZXCVBNM)
	km['z'] = makeRectangleForKey('z', normalWidth)
	km['x'] = makeRectangleForKey('x', normalWidth)
	km['c'] = makeRectangleForKey('c', normalWidth)
	km['v'] = makeRectangleForKey('v', normalWidth)
	km['b'] = makeRectangleForKey('b', normalWidth)
	km['n'] = makeRectangleForKey('n', normalWidth)
	km['m'] = makeRectangleForKey('m', normalWidth)
	km[','] = makeRectangleForKey(',', normalWidth)
	km['.'] = makeRectangleForKey('.', normalWidth)
	km['/'] = makeRectangleForKey('/', normalWidth)

	// Специальные клавиши (для полноты картины, если нужно)
	km[' '] = makeRectangleForKey(' ', spaceWidth) // Пробел
	km['\t'] = makeRectangleWithLabel("Tab", wideWidth)
	km['\r'] = makeRectangleWithLabel("Enter", extraWideWidth)
	km['\b'] = makeRectangleWithLabel("Backspace", wideWidth)
	km['\x1b'] = makeRectangleWithLabel("Esc", normalWidth)

	// Добавляем поддержку заглавных букв
	km['Q'] = km['q']
	km['W'] = km['w']
	km['E'] = km['e']
	km['R'] = km['r']
	km['T'] = km['t']
	km['Y'] = km['y']
	km['U'] = km['u']
	km['I'] = km['i']
	km['O'] = km['o']
	km['P'] = km['p']
	km['A'] = km['a']
	km['S'] = km['s']
	km['D'] = km['d']
	km['F'] = km['f']
	km['G'] = km['g']
	km['H'] = km['h']
	km['J'] = km['j']
	km['K'] = km['k']
	km['L'] = km['l']
	km['Z'] = km['z']
	km['X'] = km['x']
	km['C'] = km['c']
	km['V'] = km['v']
	km['B'] = km['b']
	km['N'] = km['n']
	km['M'] = km['m']

	return km
}

func makeKeyboard() (*fyne.Container, map[rune]Key) {
	keyboard := makeKeyboardKeyBinding()

	row1 := container.NewHBox(
		keyboard['`'].cont, keyboard['1'].cont, keyboard['2'].cont, keyboard['3'].cont,
		keyboard['4'].cont, keyboard['5'].cont, keyboard['6'].cont, keyboard['7'].cont,
		keyboard['8'].cont, keyboard['9'].cont, keyboard['0'].cont, keyboard['-'].cont,
		keyboard['='].cont, keyboard['\\'].cont,
	)

	// Ряд 2: QWERTYUIOP
	row2 := container.NewHBox(
		keyboard['q'].cont, keyboard['w'].cont, keyboard['e'].cont, keyboard['r'].cont,
		keyboard['t'].cont, keyboard['y'].cont, keyboard['u'].cont, keyboard['i'].cont,
		keyboard['o'].cont, keyboard['p'].cont, keyboard['['].cont, keyboard[']'].cont,
	)

	// Ряд 3: ASDFGHJKL
	row3 := container.NewHBox(
		keyboard['a'].cont, keyboard['s'].cont, keyboard['d'].cont, keyboard['f'].cont,
		keyboard['g'].cont, keyboard['h'].cont, keyboard['j'].cont, keyboard['k'].cont,
		keyboard['l'].cont, keyboard[';'].cont, keyboard['\''].cont,
	)

	// Ряд 4: ZXCVBNM
	row4 := container.NewHBox(
		keyboard['z'].cont, keyboard['x'].cont, keyboard['c'].cont, keyboard['v'].cont,
		keyboard['b'].cont, keyboard['n'].cont, keyboard['m'].cont, keyboard[','].cont,
		keyboard['.'].cont, keyboard['/'].cont,
	)

	// Ряд 5: Пробел (опционально, если нужен)
	// row5 := container.NewHBox(keyboard[' '].cont)

	content := container.NewVBox(
		row1,
		row2,
		row3,
		row4,
		// row5, // Раскомментировать если нужен пробел
	)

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
