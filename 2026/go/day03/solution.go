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

	part1, part2 := 0, 0
	var marked []aoc.Point2
	for index := 0; index < width*height; index++ {
		x, y := index/height, index%height
		if !isMarked(x, y) {
			continue
		}
		for _, start := range marked {
			edge := aoc.Direction{DX: x - start.X, DY: y - start.Y}
			// Use the edge ending at the last corner in column-first order.
			if edge.DY <= 0 {
				continue
			}
			offset := edge.Rotate(1)
			if isMarked(x+offset.DX, y+offset.DY) && isMarked(start.X+offset.DX, start.Y+offset.DY) {
				part2++
				if edge.DX == 0 {
					part1++
				}
			}
		}
		marked = append(marked, aoc.Point2{X: x, Y: y})
	}
	return strconv.Itoa(part1), strconv.Itoa(part2), nil
}
