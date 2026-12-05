package day05

import (
	"fmt"
	"strconv"
	"strings"
)

type button func(int) (int, error)

func parseButtons(input string) ([]button, error) {
	var buttons []button
	for _, token := range strings.Fields(input) {
		if len(token) < 3 || token[0] != '[' || token[len(token)-1] != ']' {
			return nil, fmt.Errorf("invalid button %q", token)
		}
		label := token[1 : len(token)-1]
		var b button
		switch {
		case label == "oct":
			b = func(n int) (int, error) { return strconv.Atoi(strconv.FormatInt(int64(n), 8)) }
		case label == "bksp":
			b = func(n int) (int, error) { return n / 10, nil }
		case len(label) == 1 && isDigit(label[0]):
			digit := int(label[0] - '0')
			b = func(n int) (int, error) { return n*10 + digit, nil }
		case len(label) == 2 && isDigit(label[1]) && (label[0] == '*' || label[0] == '/'):
			operand := int(label[1] - '0')
			if label[0] == '*' {
				b = func(n int) (int, error) { return n * operand, nil }
			} else {
				b = func(n int) (int, error) {
					if operand == 0 {
						return 0, fmt.Errorf("cannot divide by zero")
					}
					return n / operand, nil
				}
			}
		case len(label) == 4 && label[1:3] == "->" && isDigit(label[0]) && isDigit(label[3]):
			from, to := label[:1], label[3:]
			b = func(n int) (int, error) {
				return strconv.Atoi(strings.ReplaceAll(strconv.Itoa(n), from, to))
			}
		default:
			return nil, fmt.Errorf("unknown button %q", token)
		}
		buttons = append(buttons, b)
	}
	return buttons, nil
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}
