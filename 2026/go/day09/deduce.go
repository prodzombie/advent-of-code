package day09

import (
	"aoc2026/aoc/geometry"
	"aoc2026/aoc/grid"
)

func propagate(board grid.Grid[tile]) grid.Grid[tile] {
	width, height := board.Dimensions()
	rows := make([][]tile, height)
	queue := make([]geometry.Point2, 0)
	for y := range rows {
		rows[y] = make([]tile, 0, width)
		for x := 0; x < width; x++ {
			at := geometry.Point2{X: x, Y: y}
			t, ok := board.CellAt(at)
			if !ok {
				break
			}
			rows[y] = append(rows[y], t)
			if t.kind == '.' {
				queue = append(queue, at)
			}
		}
	}
	cellAt := func(at geometry.Point2) (tile, bool) {
		if at.Y < 0 || at.Y >= height || at.X < 0 || at.X >= len(rows[at.Y]) {
			return tile{}, false
		}
		return rows[at.Y][at.X], true
	}
	for head := 0; head < len(queue); head++ {
		at := queue[head]
		before := rows[at.Y][at.X]
		if before.kind != '.' {
			continue
		}
		after := deduceTile(cellAt, at, before)
		rows[at.Y][at.X] = after
		for i, direction := range grid.CardinalDirections() {
			if before.edges[i] == after.edges[i] {
				continue
			}
			next := at.Step(direction)
			if neighbor, ok := cellAt(next); ok && neighbor.edges[(i+2)%4] == undecided {
				queue = append(queue, next)
			}
		}
	}
	return grid.FromRows(rows)
}

func deduceTile(cellAt func(geometry.Point2) (tile, bool), at geometry.Point2, t tile) tile {
	for i, direction := range grid.CardinalDirections() {
		if t.edges[i] == undecided {
			if neighbor, ok := cellAt(at.Step(direction)); ok {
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
