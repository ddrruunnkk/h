package hw02unpackstring

import (
	"errors"
	"strings"
	"unicode"
)

var ErrInvalidString = errors.New("invalid string")

func Unpack(str string) (string, error) {
	if str == "" {
		return "", nil
	}
	runes := []rune(str)
	if unicode.IsDigit(runes[0]) {
		return "", ErrInvalidString
	}
	var res strings.Builder
	for i := 0; i < len(runes); i++ {
		if unicode.IsDigit(runes[i]) {
			if i > 0 && unicode.IsDigit(runes[i-1]) {
				return "", ErrInvalidString
			}
			continue
		}
		i = processChar(&res, runes, i)
	}
	return res.String(), nil
}

func processChar(res *strings.Builder, runes []rune, i int) int {
	current := runes[i]
	if i+1 >= len(runes) || !unicode.IsDigit(runes[i+1]) {
		res.WriteRune(current)
		return i
	}
	count := int(runes[i+1] - '0')
	if count == 0 {
		return i + 1
	}
	for k := 0; k < count; k++ {
		res.WriteRune(current)
	}
	return i + 1
}
