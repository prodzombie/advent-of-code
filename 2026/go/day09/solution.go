package day09

import (
	"errors"
	"strconv"

	"aoc2026/aoc/geometry"
	"aoc2026/aoc/grid"
)

func Solve(input string) (string, string, error) {
	board := scan(input)
	for changed := true; changed; {
		board, changed = deducePass(board)
	}

	part1 := printTime(board)
	repaired, ok := repair(board)
	if !ok {
		return part1, "", errors.New("no single loop covers every trace")
	}
	return part1, printTime(repaired), nil
}

func printTime(board grid.Grid[tile]) string {
	baseTime := map[rune]int64{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}
	var total int64
	width, height := board.Dimensions()
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			t, ok := board.CellAt(geometry.Point2{X: x, Y: y})
			if !ok {
				break
			}
			total += baseTime[t.kind] * int64(t.printingFactor)
		}
	}
	return strconv.FormatInt(total, 10)
}
