package day09

import (
	"aoc2026/aoc/geometry"
	"aoc2026/aoc/grid"
)

func deducePass(board grid.Grid[tile]) (grid.Grid[tile], bool) {
	width, height := board.Dimensions()
	rows := make([][]tile, height)
	changed := false
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			at := geometry.Point2{X: x, Y: y}
			t, ok := board.CellAt(at)
			if !ok {
				break
			}
			if t.kind == '.' {
				next := deduceTile(board, at, t)
				changed = changed || next != t
				t = next
			}
			rows[y] = append(rows[y], t)
		}
	}
	return grid.FromRows(rows), changed
}

func deduceTile(board grid.Grid[tile], at geometry.Point2, t tile) tile {
	for i, direction := range grid.CardinalDirections() {
		if t.edges[i] == undecided {
			if neighbor, ok := board.CellAt(at.Step(direction)); ok {
				t.edges[i] = neighbor.edges[(i+2)%4]
			}
		}
	}

	var match rune
	for _, shape := range "|-LJ7F" {
		if !fits(t.edges, shapeEdges[shape]) {
			continue
		}
		if match != 0 {
			return t
		}
		match = shape
	}
	if match != 0 {
		t.kind, t.edges = match, shapeEdges[match]
	}
	return t
}

func fits(known, candidate [4]connection) bool {
	for i, edge := range known {
		if edge != undecided && edge != candidate[i] {
			return false
		}
	}
	return true
}
