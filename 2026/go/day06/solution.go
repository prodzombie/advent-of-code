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

func centerLight(fromA, fromB map[int]int, width int) (int, error) {
	for id, distance := range fromA {
		if distance == width && fromB[id] == width {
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
	fromA, fromB, width, err := cornerDistances(lights)
	if err != nil {
		return "", "", err
	}
	center, err := centerLight(fromA, fromB, width)
	if err != nil {
		return "", "", err
	}
	partOne := strconv.Itoa(center)
	if _, exists := fromA[2026]; !exists {
		return partOne, "", nil
	}
	anchors := map[int]geometry.Point2{
		1: {X: 47, Y: 30},
		2: {X: 29, Y: 59},
		3: {X: 56, Y: 35},
	}
	p, err := alignPosition(temporaryPositions(fromA, fromB, width), anchors, 2026)
	if err != nil {
		return partOne, "", err
	}
	return partOne, fmt.Sprintf("%d,%d", p.X, p.Y), nil
}
