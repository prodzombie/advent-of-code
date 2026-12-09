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

func collectPaths(board grid.Grid[tile]) (tracePaths, [][]tile, bool) {
	width, height := board.Dimensions()
	paths := tracePaths{width: width, sets: dsu.New(width * height)}
	rows := make([][]tile, height)
	closed := false
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			at := geometry.Point2{X: x, Y: y}
			t, ok := board.CellAt(at)
			if !ok {
				break
			}
			rows[y] = append(rows[y], t)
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
					return paths, nil, false
				}
				if i == 1 || i == 2 {
					if !paths.sets.Unite(paths.index(at), paths.index(next)) {
						closed = true
					}
				}
			}
		}
	}
	if closed {
		for y, row := range rows {
			for x, t := range row {
				if t.kind != '#' && paths.sets.Size(y*width+x) != paths.count {
					return paths, nil, false
				}
			}
		}
	}
	return paths, rows, paths.count > 0
}

func repair(board grid.Grid[tile]) (grid.Grid[tile], bool) {
	for {
		for changed := true; changed; {
			board, changed = deducePass(board)
		}
		paths, rows, ok := collectPaths(board)
		if !ok {
			return board, false
		}
		var guess geometry.Point2
		var choices []rune
		pruned := false
		for y, row := range rows {
			for x, t := range row {
				if t.kind != '.' {
					continue
				}
				at := geometry.Point2{X: x, Y: y}
				for i, direction := range grid.CardinalDirections() {
					if t.edges[i] == undecided && paths.prematureLoop(at, at.Step(direction)) {
						rows[y][x].edges[i] = forbidden
						pruned = true
					}
				}
				var candidates []rune
				for _, shape := range "|-LJ7F" {
					if fits(rows[y][x].edges, shapeEdges[shape]) {
						candidates = append(candidates, shape)
					}
				}
				if len(candidates) == 0 {
					return board, false
				}
				if choices == nil || len(candidates) < len(choices) {
					guess, choices = at, candidates
				}
			}
		}
		if pruned {
			board = grid.FromRows(rows)
			continue
		}
		if choices == nil {
			return board, true
		}
		for _, shape := range choices {
			t := &rows[guess.Y][guess.X]
			t.kind, t.edges = shape, shapeEdges[shape]
			if solved, ok := repair(grid.FromRows(rows)); ok {
				return solved, true
			}
		}
		return board, false
	}
}
