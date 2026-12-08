package day08

import (
	"fmt"
	"strings"
)

func Solve(input string) (string, string, error) {
	var seed string
	var start, length int
	_, err := fmt.Sscanf(strings.TrimSpace(input), "Seed: %s\nPassword start: %d\nPassword length: %d", &seed, &start, &length)
	if err != nil {
		return "", "", fmt.Errorf("read password parameters: %w", err)
	}
	if start < 1 || length < 1 {
		return "", "", fmt.Errorf("password start and length must be positive")
	}

	word := []byte(seed)
	offset := start - 1
	for step := 1; len(word)-offset < length; step++ {
		windowStart := step - 1
		if step > len(word)-windowStart {
			return "", "", fmt.Errorf("seed is too short for step %d", step)
		}
		for i := windowStart + step - 1; i >= windowStart; i-- {
			word = append(word, word[i])
		}
	}
	return string(word[offset : offset+length]), "", nil
}
