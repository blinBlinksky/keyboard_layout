package screen

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type Key struct {
	Cont *fyne.Container
	Rect *canvas.Rectangle
}

func makeRectangleWithLabel(label string, width float32) Key {
	rect := canvas.NewRectangle(color.Transparent)
	rect.SetMinSize(fyne.NewSize(width, 50))
	rect.StrokeColor = color.White
	rect.StrokeWidth = 1

	text := widget.NewLabel(label)
	text.Alignment = fyne.TextAlignCenter

	return Key{container.NewMax(rect, container.NewCenter(text)), rect}
}

func makeRectangleForKey(char rune, width float32) Key {
	rect := canvas.NewRectangle(color.Transparent)
	rect.SetMinSize(fyne.NewSize(width, 50))
	rect.StrokeColor = color.White
	rect.StrokeWidth = 1

	label := widget.NewLabel(string(char))
	label.Alignment = fyne.TextAlignCenter

	return Key{container.NewMax(rect, container.NewCenter(label)), rect}
}

func makeEmptyRectangle(width float32) Key {
	rect := canvas.NewRectangle(color.Transparent)
	rect.SetMinSize(fyne.NewSize(width, 50))
	return Key{container.NewMax(rect), rect}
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
	km['⇧'] = makeRectangleWithLabel("Shift", normalWidth)
	km['⌃'] = makeRectangleWithLabel("Control", normalWidth)
	km['⌘'] = makeRectangleWithLabel("Command", normalWidth)
	km['⌥'] = makeRectangleWithLabel("Option", normalWidth)
	km['⇪'] = makeRectangleWithLabel("CAPSLOCK", wideWidth)
	km['*'] = makeEmptyRectangle(normalWidth)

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

func MakeHalfKeyboard() (*fyne.Container, map[rune]Key) {
	keyboard := makeKeyboardKeyBinding()

	keyboard[' '] = makeRectangleWithLabel(" ", float32(150))

	row1 := container.NewHBox(
		keyboard['*'].Cont, keyboard['1'].Cont, keyboard['2'].Cont, keyboard['3'].Cont,
		keyboard['4'].Cont, keyboard['5'].Cont,
	)

	// Ряд 2: QWERTYUIOP
	row2 := container.NewHBox(
		keyboard['\t'].Cont, keyboard['q'].Cont, keyboard['w'].Cont, keyboard['e'].Cont, keyboard['r'].Cont,
		keyboard['t'].Cont,
	)

	// Ряд 3: ASDFGHJKL
	row3 := container.NewHBox(
		keyboard['⇪'].Cont, keyboard['a'].Cont, keyboard['s'].Cont, keyboard['d'].Cont, keyboard['f'].Cont,
		keyboard['g'].Cont,
	)

	// Ряд 4: ZXCVBNM
	row4 := container.NewHBox(
		keyboard['⇧'].Cont, keyboard['z'].Cont, keyboard['x'].Cont, keyboard['c'].Cont, keyboard['v'].Cont,
		keyboard['b'].Cont,
	)

	spaceRow := container.NewHBox(
		keyboard['⌃'].Cont,
		keyboard['⌥'].Cont,
		keyboard['⌘'].Cont,
		keyboard[' '].Cont,
	)

	content := container.NewVBox(
		row1,
		row2,
		row3,
		row4,
		spaceRow,
		// row5, // Раскомментировать если нужен пробел
	)

	return content, keyboard
}

func MakeKeyboard() (*fyne.Container, map[rune]Key) {
	keyboard := makeKeyboardKeyBinding()

	row1 := container.NewHBox(
		keyboard['`'].Cont, keyboard['1'].Cont, keyboard['2'].Cont, keyboard['3'].Cont,
		keyboard['4'].Cont, keyboard['5'].Cont, keyboard['6'].Cont, keyboard['7'].Cont,
		keyboard['8'].Cont, keyboard['9'].Cont, keyboard['0'].Cont, keyboard['-'].Cont,
		keyboard['='].Cont, keyboard['\b'].Cont,
	)

	// Ряд 2: QWERTYUIOP
	row2 := container.NewHBox(
		keyboard['\t'].Cont, keyboard['q'].Cont, keyboard['w'].Cont, keyboard['e'].Cont, keyboard['r'].Cont,
		keyboard['t'].Cont, keyboard['y'].Cont, keyboard['u'].Cont, keyboard['i'].Cont,
		keyboard['o'].Cont, keyboard['p'].Cont, keyboard['['].Cont, keyboard[']'].Cont, keyboard['\\'].Cont,
	)

	// Ряд 3: ASDFGHJKL
	row3 := container.NewHBox(
		keyboard['⇧'].Cont, keyboard['a'].Cont, keyboard['s'].Cont, keyboard['d'].Cont, keyboard['f'].Cont,
		keyboard['g'].Cont, keyboard['h'].Cont, keyboard['j'].Cont, keyboard['k'].Cont,
		keyboard['l'].Cont, keyboard[';'].Cont, keyboard['\''].Cont, keyboard['\r'].Cont,
	)

	// Ряд 4: ZXCVBNM
	row4 := container.NewHBox(
		keyboard['⇧'].Cont, keyboard['z'].Cont, keyboard['x'].Cont, keyboard['c'].Cont, keyboard['v'].Cont,
		keyboard['b'].Cont, keyboard['n'].Cont, keyboard['m'].Cont, keyboard[','].Cont,
		keyboard['.'].Cont, keyboard['/'].Cont,
	)

	escRow := container.NewHBox(
		keyboard['\x1b'].Cont,
	)

	spaceRow := container.NewHBox(
		keyboard['⌃'].Cont,
		keyboard['⌥'].Cont,
		keyboard['⌘'].Cont,
		keyboard[' '].Cont,
		keyboard['⌘'].Cont,
		keyboard['⌥'].Cont,
	)

	content := container.NewVBox(
		escRow,
		row1,
		row2,
		row3,
		row4,
		spaceRow,
		// row5, // Раскомментировать если нужен пробел
	)

	return content, keyboard
}
