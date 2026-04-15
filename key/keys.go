package key

import (
	"fmt"
	"os"

	"github.com/eiannone/keyboard"
)

type Finger struct {
	Char rune
	Key  keyboard.Key
}

// Если ошибка -> os.Exit()??!!!
func GetFingersChan(exitKey keyboard.Key) <-chan Finger {
	// нужно ли закрывать канал keys и зачем ?
	keys := make(chan Finger)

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
			if key == exitKey {
				os.Exit(0)
			}

			fmt.Println("char ", char, " key ", key)

			keys <- Finger{char, key}
		}
	}()
	return keys
}

func MapRuneFromKey(key keyboard.Key) rune {
	switch key {
	case 32:
		return ' '
	case 9:
		return '\t'
	case 13:
		return '\r'
	case 127:
		return '\b'
	case 27:
		return '\x1b'
	default:
		return 0
	}
}
