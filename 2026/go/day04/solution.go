package day04

import (
	"strconv"
	"strings"
	"sync"

	"aoc2026/aoc/parse"
)

func Solve(input string) (string, string, error) {
	lines := parse.NonEmptyLinesFromString(input)
	partTwo := joinedPrefixLength(lines)
	total := 0
	for length := range prefixLengths(lines) {
		total += length
	}
	return strconv.Itoa(total), strconv.Itoa(<-partTwo), nil
}

// joinedPrefixLength sends one result for the lines joined in input order.
func joinedPrefixLength(lines []string) <-chan int {
	partTwoResult := make(chan int, 1)
	go func() {
		partTwoResult <- repeatedPrefixLength(strings.Join(lines, ""))
	}()
	return partTwoResult
}

// prefixLengths sends one length per line in completion order, then closes.
func prefixLengths(lines []string) <-chan int {
	const workerCount = 4
	jobs := make(chan string)
	results := make(chan int)
	var workers sync.WaitGroup
	workers.Add(workerCount)
	for i := 0; i < workerCount; i++ {
		go func() {
			defer workers.Done()
			for line := range jobs {
				results <- repeatedPrefixLength(line)
			}
		}()
	}
	go func() {
		for _, line := range lines {
			jobs <- line
		}
		close(jobs)
		workers.Wait()
		close(results)
	}()
	return results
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
