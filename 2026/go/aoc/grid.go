package aoc

import "slices"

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

var directions = [...]Direction{
	{-1, -1}, {0, -1}, {1, -1},
	{-1, 0}, {1, 0},
	{-1, 1}, {0, 1}, {1, 1},
}

func Directions() [8]Direction { return directions }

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

func ReadGrid(input string) Grid[rune] {
	return GridFromLines(ReadLines(input))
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
	for _, direction := range directions {
		if cell, ok := g.CellAt(step(p, direction)); ok && predicate(cell) {
			count++
		}
	}
	return count
}

// FindCell returns the first matching point in row-major order.
func FindCell[T comparable](g Grid[T], target T) (Point2, bool) {
	for y, row := range g.rows {
		for x, cell := range row {
			if cell == target {
				return Point2{x, y}, true
			}
		}
	}
	return Point2{}, false
}

func MovePoint(p Point2, direction Direction, width, height int) (Point2, bool) {
	next := step(p, direction)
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
	for p := step(start, direction); ; p = step(p, direction) {
		cell, ok := g.CellAt(p)
		if !ok {
			return Point2{}, false
		}
		if cell == target {
			return p, true
		}
	}
}

func step(p Point2, direction Direction) Point2 {
	return Point2{p.X + direction.DX, p.Y + direction.DY}
}
