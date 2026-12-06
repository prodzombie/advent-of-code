package day04

import (
	"strconv"
	"strings"

	"aoc2026/aoc/parse"
)

func Solve(input string) (string, string, error) {
	lines := parse.NonEmptyLinesFromString(input)
	partTwoResult := make(chan int, 1)
	go func() {
		partTwoResult <- repeatedPrefixLength(strings.Join(lines, ""))
	}()

	total := 0
	for _, line := range lines {
		total += repeatedPrefixLength(line)
	}
	partTwo := <-partTwoResult
	return strconv.Itoa(total), strconv.Itoa(partTwo), nil
}

func repeatedPrefixLength(line string) int {
	barcode := []rune(line)
	for length := 1; length < len(barcode); length++ {
		pattern := append([]rune(nil), barcode[:length]...)
		matches := true
		for i := length; i < len(barcode); i++ {
			slot := i % length
			symbol := barcode[i]
			if pattern[slot] == '?' {
				pattern[slot] = symbol
			} else if symbol != '?' && pattern[slot] != symbol {
				matches = false
				break
			}
		}
		if matches {
			return length
		}
	}
	return len(barcode)
}
