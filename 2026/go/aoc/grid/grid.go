// Package grid provides two-dimensional grids with row, cell, and neighbor lookup.
package grid

import (
	"aoc2026/aoc/geometry"
	"slices"

	"aoc2026/aoc/parse"
)

var (
	north     = geometry.Direction{DX: 0, DY: -1}
	northeast = geometry.Direction{DX: 1, DY: -1}
	east      = geometry.Direction{DX: 1, DY: 0}
	southeast = geometry.Direction{DX: 1, DY: 1}
	south     = geometry.Direction{DX: 0, DY: 1}
	southwest = geometry.Direction{DX: -1, DY: 1}
	west      = geometry.Direction{DX: -1, DY: 0}
	northwest = geometry.Direction{DX: -1, DY: -1}
)

// CardinalDirections returns the four cardinal directions clockwise from north.
func CardinalDirections() [4]geometry.Direction {
	return [4]geometry.Direction{north, east, south, west}
}

// DiagonalDirections returns the four diagonal directions clockwise from northeast.
func DiagonalDirections() [4]geometry.Direction {
	return [4]geometry.Direction{northeast, southeast, southwest, northwest}
}

// Directions returns all eight directions in row-major order.
func Directions() [8]geometry.Direction {
	return [8]geometry.Direction{northwest, north, northeast, west, east, southwest, south, southeast}
}

// Grid stores rows of possibly different lengths.
type Grid[T any] struct {
	rows [][]T
}

func FromRows[T any](rows [][]T) Grid[T] {
	grid := Grid[T]{rows: make([][]T, len(rows))}
	for i, row := range rows {
		grid.rows[i] = slices.Clone(row)
	}
	return grid
}

// Parse trims each line and discards lines that are empty after trimming.
func Parse(input string) Grid[rune] {
	return FromLines(parse.NonEmptyLinesFromString(input))
}

// FromLines preserves each supplied line as a row with one cell per rune.
func FromLines(lines []string) Grid[rune] {
	rows := make([][]rune, len(lines))
	for i, line := range lines {
		rows[i] = []rune(line)
	}
	return Grid[rune]{rows: rows}
}

// Dimensions returns the widest row's length and the number of rows.
func (g Grid[T]) Dimensions() (width, height int) {
	for _, row := range g.rows {
		width = max(width, len(row))
	}
	return width, len(g.rows)
}

func InBounds(p geometry.Point2, width, height int) bool {
	return p.X >= 0 && p.X < width && p.Y >= 0 && p.Y < height
}

func (g Grid[T]) CellAt(p geometry.Point2) (T, bool) {
	if p.Y >= 0 && p.Y < len(g.rows) && p.X >= 0 && p.X < len(g.rows[p.Y]) {
		return g.rows[p.Y][p.X], true
	}
	var zero T
	return zero, false
}

func (g Grid[T]) CountNeighborsWhere(p geometry.Point2, predicate func(T) bool) int {
	count := 0
	for _, direction := range Directions() {
		if cell, ok := g.CellAt(p.Step(direction)); ok && predicate(cell) {
			count++
		}
	}
	return count
}

// FindCell returns the first matching point in row-major order.
func FindCell[T comparable](g Grid[T], target T) (geometry.Point2, bool) {
	for y, row := range g.rows {
		if x := slices.Index(row, target); x >= 0 {
			return geometry.Point2{X: x, Y: y}, true
		}
	}
	return geometry.Point2{}, false
}

func MovePoint(p geometry.Point2, direction geometry.Direction, width, height int) (geometry.Point2, bool) {
	next := p.Step(direction)
	if InBounds(next, width, height) {
		return next, true
	}
	return geometry.Point2{}, false
}

// Raycast starts one step past start and stops at the first missing cell.
func Raycast[T comparable](g Grid[T], start geometry.Point2, direction geometry.Direction, target T) (geometry.Point2, bool) {
	if direction == (geometry.Direction{}) {
		return geometry.Point2{}, false
	}
	for p := start.Step(direction); ; p = p.Step(direction) {
		cell, ok := g.CellAt(p)
		if !ok {
			return geometry.Point2{}, false
		}
		if cell == target {
			return p, true
		}
	}
}
