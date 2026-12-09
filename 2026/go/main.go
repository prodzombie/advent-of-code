package main

import (
	"flag"
	"fmt"
	"os"

	"aoc2026/day01"
	"aoc2026/day02"
	"aoc2026/day03"
	"aoc2026/day04"
	"aoc2026/day05"
	"aoc2026/day06"
	"aoc2026/day07"
	"aoc2026/day08"
	"aoc2026/day09"
)

var solvers = map[int]func(string) (string, string, error){
	1: day01.Solve,
	2: day02.Solve,
	3: day03.Solve,
	4: day04.Solve,
	5: day05.Solve,
	6: day06.Solve,
	7: day07.Solve,
	8: day08.Solve,
	9: day09.Solve,
}

func inputPath(day int) string {
	return fmt.Sprintf("../inputs/day%02d/input.txt", day)
}

func main() {
	day := flag.Int("day", 1, "day to solve")
	flag.Parse()
	solve, ok := solvers[*day]
	if !ok || flag.NArg() > 1 {
		fail("Usage: aoc2026 [-day 1|2|3|4|5|6|7|8|9] [input-path]")
	}

	path := inputPath(*day)
	if flag.NArg() == 1 {
		path = flag.Arg(0)
	}
	input, err := os.ReadFile(path)
	if err != nil {
		fail(err.Error())
	}
	part1, part2, err := solve(string(input))
	if err != nil {
		fail(err.Error())
	}
	fmt.Printf("Part 1: %s\nPart 2: %s\n", part1, part2)
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}
