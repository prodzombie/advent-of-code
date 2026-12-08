package day08

import (
	"fmt"
	"math"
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

	const shift = 100_000_000_000_000
	if start > math.MaxInt-shift || length-1 > math.MaxInt-(start+shift) {
		return "", "", fmt.Errorf("password position is too large")
	}
	if len(seed) < 2 {
		return "", "", fmt.Errorf("seed is too short for step 2")
	}
	return password(seed, start, length), password(seed, start+shift, length), nil
}

func password(seed string, start, length int) string {
	letters := make([]byte, length)
	for i := range letters {
		target := start - 1 + i
		for target >= len(seed) {
			step, blockStart := blockForIndex(len(seed), target)
			target = sourceIndex(step, blockStart, target)
		}
		letters[i] = seed[target]
	}
	return string(letters)
}

func sourceIndex(step, blockStart, target int) int {
	return 2*step - 2 - (target - blockStart)
}

func blockForIndex(seedLength, target int) (step, blockStart int) {
	offset := target - seedLength
	low, high := 1, offset+1
	blockStart = seedLength
	for low < high {
		mid := high - (high-low)/2
		a, b := mid, mid-1
		if mid%2 == 0 {
			a /= 2
		} else {
			b /= 2
		}
		if b <= offset/a {
			low = mid
			blockStart = seedLength + a*b
		} else {
			high = mid - 1
		}
	}
	return low, blockStart
}
