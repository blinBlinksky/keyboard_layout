package key

import (
	hook "github.com/robotn/gohook"
)

type KeyEvent struct {
	KeyChar rune // Символ клавиши (будет '⇧' для Shift)
	KeyCode uint16
	IsDown  bool // true = нажата, false = отпущена
}

func GetKeyEvents() <-chan KeyEvent {
	ch := make(chan KeyEvent)

	go func() {

		evChan := hook.Start()
		defer hook.End()

		for ev := range evChan {
			// Нас интересуют только нажатия и отпускания клавиш
			if ev.Kind == hook.KeyDown || ev.Kind == hook.KeyUp {
				event := KeyEvent{
					KeyChar: ev.Keychar,
					KeyCode: ev.Keycode,
					IsDown:  ev.Kind == hook.KeyDown,
				}
				ch <- event
			}
		}
	}()

	return ch
}

func MapKeyCodeToRune(code uint16) rune {
	keyMap := map[uint16]rune{
		// Буквы (Set 1 scan codes)
		30: 'a', // A
		48: 'b', // B
		46: 'c', // C
		32: 'd', // D
		18: 'e', // E
		33: 'f', // F
		34: 'g', // G
		35: 'h', // H
		23: 'i', // I
		36: 'j', // J
		37: 'k', // K
		38: 'l', // L
		50: 'm', // M
		49: 'n', // N
		24: 'o', // O
		25: 'p', // P
		16: 'q', // Q
		19: 'r', // R
		31: 's', // S
		20: 't', // T
		22: 'u', // U
		47: 'v', // V
		17: 'w', // W
		45: 'x', // X
		21: 'y', // Y
		44: 'z', // Z

		// Цифры
		2:  '1',
		3:  '2',
		4:  '3',
		5:  '4',
		6:  '5',
		7:  '6',
		8:  '7',
		9:  '8',
		10: '9',
		11: '0',

		// Специальные клавиши
		28: '⏎',  // Enter
		15: '\t', // Tab
		57: ' ',  // Space
		1:  '⎋',  // Escape
		14: '⌫',  // Backspace
		83: '⌦',  // Delete (Forward)

		// Стрелки
		72: '↑', // Up
		80: '↓', // Down
		75: '←', // Left
		77: '→', // Right

		// Модификаторы
		42:  '⇧', // Left Shift
		54:  '⇧', // Right Shift
		56:  '⌥', // Left Alt (Option)
		100: '⌥', // Right Alt
		29:  '⌃', // Left Control
		97:  '⌃', // Right Control
		55:  '⌘', // Left Command
		58:  '⇪',
	}

	if char, ok := keyMap[code]; ok {
		return char
	}
	return 0
}
