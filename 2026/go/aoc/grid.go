package aoc

import (
	"slices"

	"aoc2026/aoc/parse"
)

type Direction struct {
	DX, DY int
}

// Rotate turns d clockwise by quarterTurns on a grid whose Y axis points down.
func (d Direction) Rotate(quarterTurns int) Direction {
	for turns := (quarterTurns%4 + 4) % 4; turns > 0; turns-- {
		d.DX, d.DY = -d.DY, d.DX
	}
	return d
}

var (
	north     = Direction{0, -1}
	northeast = Direction{1, -1}
	east      = Direction{1, 0}
	southeast = Direction{1, 1}
	south     = Direction{0, 1}
	southwest = Direction{-1, 1}
	west      = Direction{-1, 0}
	northwest = Direction{-1, -1}
)

// CardinalDirections returns the four cardinal directions clockwise from north.
func CardinalDirections() [4]Direction {
	return [4]Direction{north, east, south, west}
}

// DiagonalDirections returns the four diagonal directions clockwise from northeast.
func DiagonalDirections() [4]Direction {
	return [4]Direction{northeast, southeast, southwest, northwest}
}

// Directions returns all eight directions in row-major order.
func Directions() [8]Direction {
	return [8]Direction{northwest, north, northeast, west, east, southwest, south, southeast}
}

// Grid stores rows of possibly different lengths.
type Grid[T any] struct {
	rows [][]T
}

func GridFromRows[T any](rows [][]T) Grid[T] {
	grid := Grid[T]{rows: make([][]T, len(rows))}
	for i, row := range rows {
		grid.rows[i] = slices.Clone(row)
	}
	return grid
}

func ParseGrid(input string) Grid[rune] {
	return GridFromLines(parse.NonEmptyLinesFromString(input))
}

// GridFromLines preserves each supplied line as a row with one cell per rune.
func GridFromLines(lines []string) Grid[rune] {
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

func InBounds(p Point2, width, height int) bool {
	return p.X >= 0 && p.X < width && p.Y >= 0 && p.Y < height
}

func (g Grid[T]) CellAt(p Point2) (T, bool) {
	if p.Y >= 0 && p.Y < len(g.rows) && p.X >= 0 && p.X < len(g.rows[p.Y]) {
		return g.rows[p.Y][p.X], true
	}
	var zero T
	return zero, false
}

func (g Grid[T]) CountNeighborsWhere(p Point2, predicate func(T) bool) int {
	count := 0
	for _, direction := range Directions() {
		if cell, ok := g.CellAt(p.Step(direction)); ok && predicate(cell) {
			count++
		}
	}
	return count
}

// FindCell returns the first matching point in row-major order.
func FindCell[T comparable](g Grid[T], target T) (Point2, bool) {
	for y, row := range g.rows {
		if x := slices.Index(row, target); x >= 0 {
			return Point2{x, y}, true
		}
	}
	return Point2{}, false
}

func MovePoint(p Point2, direction Direction, width, height int) (Point2, bool) {
	next := p.Step(direction)
	if InBounds(next, width, height) {
		return next, true
	}
	return Point2{}, false
}

// Raycast starts one step past start and stops at the first missing cell.
func Raycast[T comparable](g Grid[T], start Point2, direction Direction, target T) (Point2, bool) {
	if direction == (Direction{}) {
		return Point2{}, false
	}
	for p := start.Step(direction); ; p = p.Step(direction) {
		cell, ok := g.CellAt(p)
		if !ok {
			return Point2{}, false
		}
		if cell == target {
			return p, true
		}
	}
}

// Step returns p displaced by direction, independent of grid bounds.
func (p Point2) Step(direction Direction) Point2 {
	return Point2{p.X + direction.DX, p.Y + direction.DY}
}
