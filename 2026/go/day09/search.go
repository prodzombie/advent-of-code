package day09

import (
	"aoc2026/aoc/dsu"
	"aoc2026/aoc/geometry"
	"aoc2026/aoc/grid"
)

type tracePaths struct {
	sets  *dsu.DSU
	width int
	count int
}

func (p tracePaths) index(at geometry.Point2) int {
	return at.Y*p.width + at.X
}

func (p tracePaths) prematureLoop(at, next geometry.Point2) bool {
	a, b := p.index(at), p.index(next)
	return p.sets.Find(a) == p.sets.Find(b) && p.sets.Size(a) < p.count
}

func collectPaths(board tileBoard) (tracePaths, bool) {
	width := 0
	for _, row := range board {
		width = max(width, len(row))
	}
	paths := tracePaths{width: width, sets: dsu.New(width * len(board))}
	cycleTile := -1
	for y, row := range board {
		for x, t := range row {
			at := geometry.Point2{X: x, Y: y}
			if t.kind == '#' {
				continue
			}
			paths.count++
			for i, direction := range grid.CardinalDirections() {
				if t.edges[i] != required {
					continue
				}
				next := at.Step(direction)
				neighbor, ok := board.CellAt(next)
				if !ok || neighbor.edges[(i+2)%4] != required {
					return paths, false
				}
				if i == 1 || i == 2 {
					if !paths.sets.Unite(paths.index(at), paths.index(next)) {
						cycleTile = paths.index(at)
					}
				}
			}
		}
	}
	// A trace has at most two edges, so a closed component cannot grow.
	if cycleTile >= 0 && paths.sets.Size(cycleTile) != paths.count {
		return paths, false
	}
	return paths, paths.count > 0
}

func repair(board tileBoard) (tileBoard, bool) {
	return repairPropagated(propagate(board))
}

func repairPropagated(board tileBoard) (tileBoard, bool) {
	for {
		paths, ok := collectPaths(board)
		if !ok {
			return board, false
		}
		var guess geometry.Point2
		var choices []rune
		pruned := false
		for y, row := range board {
			for x, t := range row {
				if t.kind != '.' {
					continue
				}
				at := geometry.Point2{X: x, Y: y}
				for i, direction := range grid.CardinalDirections() {
					if t.edges[i] == undecided && paths.prematureLoop(at, at.Step(direction)) {
						board[y][x].edges[i] = forbidden
						pruned = true
					}
				}
				var buffer [len(pipeShapes)]rune
				candidates := matchingShapes(board[y][x].edges, buffer[:])
				if len(candidates) == 0 {
					return board, false
				}
				if choices == nil || len(candidates) < len(choices) {
					guess = at
					choices = append(choices[:0], candidates...)
				}
			}
		}
		if pruned {
			propagate(board)
			continue
		}
		if choices == nil {
			return board, true
		}
		for _, shape := range choices {
			branch := board.clone()
			t := &branch[guess.Y][guess.X]
			t.kind, t.edges = shape, shapeEdges[shape]
			if solved, ok := repair(branch); ok {
				return solved, true
			}
		}
		return board, false
	}
}
