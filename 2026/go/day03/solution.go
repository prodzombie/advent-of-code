package day03

import (
	"strconv"

	"aoc2026/aoc/geometry"
	"aoc2026/aoc/grid"
)

func Solve(input string) (string, string, error) {
	board := grid.Parse(input)
	width, height := board.Dimensions()
	isMarked := func(point geometry.Point2) bool {
		cell, ok := board.CellAt(point)
		return ok && cell == '#'
	}

	part1, part2 := 0, 0
	var marked []geometry.Point2
	for index := 0; index < width*height; index++ {
		point := geometry.Point2{X: index / height, Y: index % height}
		if !isMarked(point) {
			continue
		}
		for _, start := range marked {
			edge := geometry.Direction{DX: point.X - start.X, DY: point.Y - start.Y}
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
