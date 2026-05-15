package namecount

import (
	"errors"
	"unicode"
)

func CheckName(potName string) error {
	for _, char := range potName {
		if !unicode.IsLetter(char) {
			return errors.New("not a name")
		}
	}

	return nil
}
