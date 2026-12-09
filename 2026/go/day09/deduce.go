package day09

import (
	"aoc2026/aoc/geometry"
	"aoc2026/aoc/grid"
)

func propagate(rows tileBoard) tileBoard {
	var queue []geometry.Point2
	for y, row := range rows {
		for x, t := range row {
			if t.kind == '.' {
				queue = append(queue, geometry.Point2{X: x, Y: y})
			}
		}
	}
	for head := 0; head < len(queue); head++ {
		at := queue[head]
		before := rows[at.Y][at.X]
		if before.kind != '.' {
			continue
		}
		after := deduceTile(rows.CellAt, at, before)
		rows[at.Y][at.X] = after
		for i, direction := range grid.CardinalDirections() {
			if before.edges[i] == after.edges[i] {
				continue
			}
			next := at.Step(direction)
			if neighbor, ok := rows.CellAt(next); ok && neighbor.edges[(i+2)%4] == undecided {
				queue = append(queue, next)
			}
		}
	}
	return rows
}

func deduceTile(cellAt func(geometry.Point2) (tile, bool), at geometry.Point2, t tile) tile {
	for i, direction := range grid.CardinalDirections() {
		if t.edges[i] == undecided {
			if neighbor, ok := cellAt(at.Step(direction)); ok {
				t.edges[i] = neighbor.edges[(i+2)%4]
			}
		}
	}

	var buffer [2]rune // Two matches already establish ambiguity.
	matches := matchingShapes(t.edges, buffer[:])
	if len(matches) == 1 {
		t.kind, t.edges = matches[0], shapeEdges[matches[0]]
	}
	return t
}

const pipeShapes = "|-LJ7F"

func matchingShapes(edges [4]connection, buffer []rune) []rune {
	matches := buffer[:0]
	for _, shape := range pipeShapes {
		if fits(edges, shapeEdges[shape]) {
			matches = append(matches, shape)
			if len(matches) == len(buffer) {
				break
			}
		}
	}
	return matches
}

func fits(known, candidate [4]connection) bool {
	for i, edge := range known {
		if edge != undecided && edge != candidate[i] {
			return false
		}
	}
	return true
}
