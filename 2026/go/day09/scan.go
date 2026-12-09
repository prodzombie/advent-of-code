package day09

import (
	"slices"

	"aoc2026/aoc/geometry"
	"aoc2026/aoc/grid"
	"aoc2026/aoc/parse"
)

type connection uint8

const (
	forbidden connection = iota
	required
	undecided
)

type tile struct {
	kind           rune
	printingFactor int
	edges          [4]connection // North, east, south, west.
}

var shapeEdges = map[rune][4]connection{
	'#': {},
	'.': {undecided, undecided, undecided, undecided},
	'|': {required, forbidden, required, forbidden},
	'-': {forbidden, required, forbidden, required},
	'L': {required, required, forbidden, forbidden},
	'J': {required, forbidden, forbidden, required},
	'7': {forbidden, forbidden, required, required},
	'F': {forbidden, required, required, forbidden},
}

type tileBoard [][]tile

func (b tileBoard) CellAt(at geometry.Point2) (tile, bool) {
	if at.Y < 0 || at.Y >= len(b) || at.X < 0 || at.X >= len(b[at.Y]) {
		return tile{}, false
	}
	return b[at.Y][at.X], true
}

func (b tileBoard) clone() tileBoard {
	rows := make(tileBoard, len(b))
	for y, row := range b {
		rows[y] = slices.Clone(row)
	}
	return rows
}

func scan(input string) tileBoard {
	lines := parse.NonEmptyLinesFromString(input)
	kinds := grid.FromLines(lines)
	rows := make([][]tile, len(lines))
	for y, line := range lines {
		for x, kind := range line {
			t := tile{kind: kind, printingFactor: 1 + y + 1000*x, edges: shapeEdges[kind]}
			if kind == '.' {
				position := geometry.Point2{X: x, Y: y}
				for i, direction := range grid.CardinalDirections() {
					neighbor, ok := kinds.CellAt(position.Step(direction))
					if !ok {
						t.edges[i] = forbidden
						continue
					}
					opposite := (i + 2) % 4
					t.edges[i] = shapeEdges[neighbor][opposite]
				}
			}
			rows[y] = append(rows[y], t)
		}
	}
	return rows
}
