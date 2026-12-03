package day03

import (
	"strconv"

	"aoc2026/aoc"
)

func Solve(input string) (string, string, error) {
	grid := aoc.ParseGrid(input)
	width, height := grid.Dimensions()
	isMarked := func(point aoc.Point2) bool {
		cell, ok := grid.CellAt(point)
		return ok && cell == '#'
	}

	part1, part2 := 0, 0
	var marked []aoc.Point2
	for index := 0; index < width*height; index++ {
		point := aoc.Point2{X: index / height, Y: index % height}
		if !isMarked(point) {
			continue
		}
		for _, start := range marked {
			edge := aoc.Direction{DX: point.X - start.X, DY: point.Y - start.Y}
			// Use the edge ending at the last corner in column-first order.
			if edge.DY <= 0 {
				continue
			}
			offset := edge.Rotate(1)
			if isMarked(point.Step(offset)) && isMarked(start.Step(offset)) {
				part2++
				if edge.DX == 0 {
					part1++
				}
			}
		}
		marked = append(marked, point)
	}
	return strconv.Itoa(part1), strconv.Itoa(part2), nil
}
