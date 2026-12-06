package day06

import (
	"fmt"
	"strconv"

	"aoc2026/aoc/geometry"
)

type gridCell struct {
	id       int
	occupied bool
}

// SolveGrid reconstructs the full light grid before computing either answer.
func SolveGrid(input string) (string, string, error) {
	lights, err := parseLights(input)
	if err != nil {
		return "", "", err
	}
	fromA, fromB, width, err := cornerDistances(lights)
	if err != nil {
		return "", "", err
	}

	side := width + 1
	if len(fromA)/side != side || len(fromA)%side != 0 {
		return "", "", fmt.Errorf("lights do not fill a %d-by-%d grid", side, side)
	}
	grid := make([][]gridCell, side)
	for y := range grid {
		grid[y] = make([]gridCell, side)
	}
	for id, distanceA := range fromA {
		p := temporaryPosition(distanceA, fromB[id], width)
		if p.X < 0 || p.X >= side || p.Y < 0 || p.Y >= side || grid[p.Y][p.X].occupied {
			return "", "", fmt.Errorf("invalid grid position for light %d", id)
		}
		grid[p.Y][p.X] = gridCell{id: id, occupied: true}
	}

	if side%2 == 0 {
		return "", "", fmt.Errorf("grid has no unique center")
	}
	partOne := strconv.Itoa(grid[side/2][side/2].id)

	anchors := make(map[int]geometry.Point2, len(puzzleAnchors))
	var target geometry.Point2
	var foundTarget bool
	for y, row := range grid {
		for x, cell := range row {
			if _, known := puzzleAnchors[cell.id]; known {
				anchors[cell.id] = geometry.Point2{X: x, Y: y}
			}
			if cell.id == 2026 {
				target = geometry.Point2{X: x, Y: y}
				foundTarget = true
			}
		}
	}
	if !foundTarget {
		return partOne, "", nil
	}
	p, err := alignPoints(anchors, puzzleAnchors, target)
	if err != nil {
		return partOne, "", err
	}
	return partOne, fmt.Sprintf("%d,%d", p.X, p.Y), nil
}
