package query

import (
	"strings"
	"unicode/utf8"
)

// contains ignores capitals. lowerPart has none.
func contains(text, lowerPart string) bool {
	found, isSure := containsPlain(text, lowerPart)
	if !isSure {
		return strings.Contains(strings.ToLower(text), lowerPart)
	}
	return found
}

// containsPlain takes no memory. It is not sure about letters outside ASCII, of which
// a few are the capital of a normal letter.
func containsPlain(text, lowerPart string) (found, isSure bool) {
	if lowerPart == "" {
		return true, true
	}
	for i := range len(text) {
		switch letter := text[i]; {
		case letter >= utf8.RuneSelf:
			return false, false
		case lower(letter) == lowerPart[0] && startsWith(text[i:], lowerPart):
			return true, true
		}
	}
	return false, true
}

func startsWith(text, lowerPart string) bool {
	if len(text) < len(lowerPart) {
		return false
	}
	for i := range len(lowerPart) {
		if lower(text[i]) != lowerPart[i] {
			return false
		}
	}
	return true
}

func lower(letter byte) byte {
	if letter >= 'A' && letter <= 'Z' {
		return letter + 'a' - 'A'
	}
	return letter
}

// cantHave is true if it is sure that no value in this line of JSON has the word. That
// is much quicker to see than looking at each value.
func cantHave(line, lowerWord string) bool {
	if strings.ContainsAny(lowerWord, `"\`) || strings.IndexByte(line, '\\') >= 0 {
		return false // it can be written in another way
	}
	found, isSure := containsPlain(line, lowerWord)
	return isSure && !found
}
