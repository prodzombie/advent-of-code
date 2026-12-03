package aoc

import (
	"fmt"
	"math/big"
	"strings"
	"unicode/utf8"
)

// TrimLines trims spaces, tabs, CR and LF from each line in a new slice.
func TrimLines(lines []string) []string {
	trimmed := make([]string, len(lines))
	for i, line := range lines {
		trimmed[i] = strings.Trim(line, " \t\r\n")
	}
	return trimmed
}

// NonEmptyLines copies nonempty lines in order, preserving whitespace.
func NonEmptyLines(lines []string) []string {
	var kept []string
	for _, line := range lines {
		if line != "" {
			kept = append(kept, line)
		}
	}
	return kept
}

// ParseNonEmptyLines trims each line and discards lines that are empty after trimming.
func ParseNonEmptyLines(input string) []string {
	return NonEmptyLines(TrimLines(strings.Split(input, "\n")))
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
