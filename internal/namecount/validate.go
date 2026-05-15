package namecount

import (
	"errors"
)

func CheckName(potName string) error {
	runes := []rune(potName)
	if len(runes) == 0 {
		return errors.New("not a name")
	}

	if !isRussianLetter(runes[0]) || !isRussianLetter(runes[len(runes)-1]) {
		return errors.New("not a name")
	}

	for _, r := range runes[1 : len(runes)-1] {
		if !isRussianLetter(r) && r != '-' {
			return errors.New("not a name")
		}
	}

	return nil
}

func isRussianLetter(r rune) bool {
	return (r >= 'А' && r <= 'Я') ||
		(r >= 'а' && r <= 'я') ||
		r == 'Ё' || r == 'ё'
}
