package aoc

import (
	"fmt"
	"math/big"
	"strings"
	"unicode/utf8"
)

func TrimLine(input string) string {
	return strings.Trim(input, " \t\r\n")
}

func ReadLines(input string) []string {
	var lines []string
	for _, line := range strings.Split(input, "\n") {
		if line = TrimLine(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func ParseNatural(input string) (*big.Int, error) {
	if input == "" || strings.Trim(input, "0123456789") != "" {
		return nil, fmt.Errorf("expected unsigned decimal: %q", input)
	}
	value, _ := new(big.Int).SetString(input, 10)
	return value, nil
}

func ParseRange(input string) (start, stop *big.Int, err error) {
	left, right, ok := strings.Cut(input, "-")
	if !ok {
		return nil, nil, fmt.Errorf("expected start-stop: %q", input)
	}
	start, err = ParseNatural(left)
	if err != nil {
		return nil, nil, err
	}
	stop, err = ParseNatural(right)
	if err != nil {
		return nil, nil, err
	}
	return start, stop, nil
}

func ParseRangeStart(input string) (*big.Int, error) {
	start, _, err := ParseRange(input)
	return start, err
}

func ParseRangeStop(input string) (*big.Int, error) {
	_, stop, err := ParseRange(input)
	return stop, err
}

// ExtractDigits returns the decimal digits of the magnitude of value.
func ExtractDigits(value *big.Int) []int {
	text := strings.TrimPrefix(value.String(), "-")
	digits := make([]int, len(text))
	for i := range digits {
		digits[i] = int(text[i] - '0')
	}
	return digits
}

func ParseIntWithPrefix(input string, positive, negative rune) (*big.Int, error) {
	prefix, width := utf8.DecodeRuneInString(input)
	if width == 0 || (prefix != positive && prefix != negative) {
		return nil, fmt.Errorf("invalid prefixed integer: %q", input)
	}
	value, err := ParseNatural(input[width:])
	if err != nil {
		return nil, err
	}
	if prefix != positive {
		value.Neg(value)
	}
	return value, nil
}

func Tokenize(input string, delimiter rune) []string {
	return strings.FieldsFunc(input, func(r rune) bool { return r == delimiter })
}
