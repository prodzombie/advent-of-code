package day03

import (
	"math"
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
			dx, dy := x-start.X, y-start.Y
			// Use the edge ending at the last corner in column-first order.
			if dy <= 0 {
				continue
			}
			theta := math.Atan2(float64(dy), float64(dx))
			side := math.Hypot(float64(dx), float64(dy))
			sin, cos := math.Sincos(theta)
			// Rotate (0, side) by the edge tilt toward the left of the grid.
			offsetX := -int(math.Round(side * sin))
			offsetY := int(math.Round(side * cos))
			if isMarked(x+offsetX, y+offsetY) && isMarked(start.X+offsetX, start.Y+offsetY) {
				part2++
				if dx == 0 {
					part1++
				}
			}
		}
		marked = append(marked, aoc.Point2{X: x, Y: y})
	}
	return strconv.Itoa(part1), strconv.Itoa(part2), nil
}
