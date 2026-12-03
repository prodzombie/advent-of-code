package day03

import (
	"strconv"

	"aoc2026/aoc"
)

func Solve(input string) (string, string, error) {
	grid := aoc.ReadGrid(input)
	width, height := grid.Dimensions()
	isMarked := func(x, y int) bool {
		cell, ok := grid.CellAt(aoc.Point2{X: x, Y: y})
		return ok && cell == '#'
	}

	total := 0
	for index := 0; index < width*height; index++ {
		x, y := index/height, index%height
		if !isMarked(x, y) {
			continue
		}
		for side := 1; side <= min(x, y); side++ {
			if isMarked(x-side, y) && isMarked(x-side, y-side) && isMarked(x, y-side) {
				total++
			}
		}
	}
	return strconv.Itoa(total), "", nil
}
