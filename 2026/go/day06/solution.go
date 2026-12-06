package day06

import (
	"fmt"
	"strconv"
	"strings"

	"aoc2026/aoc/geometry"
	"aoc2026/aoc/graph"
	"aoc2026/aoc/parse"
)

func parseLights(input string) (*graph.UndirectedGraph[int], error) {
	lights := new(graph.UndirectedGraph[int])
	for _, line := range parse.NonEmptyLinesFromString(input) {
		left, right, ok := strings.Cut(line, "-")
		if !ok {
			return nil, fmt.Errorf("missing dash in %q", line)
		}
		from, err := strconv.Atoi(left)
		if err != nil {
			return nil, err
		}
		for _, id := range strings.Split(right, ",") {
			to, err := strconv.Atoi(id)
			if err != nil {
				return nil, err
			}
			lights.AddEdge(from, to)
		}
	}
	return lights, nil
}

type lightGraph = graph.UndirectedGraph[int]

func centerLight(lights *lightGraph) (int, error) {
	candidates := make(map[int]bool)
	for _, id := range lights.Nodes() {
		candidates[id] = true
	}
	for len(candidates) > 1 {
		interior := make(map[int]bool)
		for id := range candidates {
			neighbors, _ := lights.Neighbors(id)
			count := 0
			for _, neighbor := range neighbors {
				if candidates[neighbor] {
					count++
				}
			}
			if count == 4 {
				interior[id] = true
			}
		}
		if len(interior) == len(candidates) {
			break
		}
		candidates = interior
	}
	if len(candidates) == 1 {
		for id := range candidates {
			return id, nil
		}
	}
	return 0, fmt.Errorf("grid has no unique center")
}

func Solve(input string) (string, string, error) {
	lights, err := parseLights(input)
	if err != nil {
		return "", "", err
	}
	center, err := centerLight(lights)
	if err != nil {
		return "", "", err
	}
	partOne := strconv.Itoa(center)
	if _, exists := lights.Neighbors(2026); !exists {
		return partOne, "", nil
	}
	anchors := map[int]geometry.Point2{
		1: {X: 47, Y: 30},
		2: {X: 29, Y: 59},
		3: {X: 56, Y: 35},
	}
	p, err := lightPosition(lights, anchors, 2026)
	if err != nil {
		return partOne, "", err
	}
	return partOne, fmt.Sprintf("%d,%d", p.X, p.Y), nil
}
