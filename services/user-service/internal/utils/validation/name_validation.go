package validation

import (
	"strings"
	"unicode"
)

func ValidateName(name string) bool {
	name = strings.TrimSpace(name)

	if len(name) < 5 {
		return false
	}

	for _, char := range name {
		if !unicode.IsLetter(char) && char != ' ' {
			return false
		}
	}

	return true
}
