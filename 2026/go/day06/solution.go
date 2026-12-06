package day06

import (
	"fmt"
	"strconv"
	"strings"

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

func Solve(input string) (string, string, error) {
	lights, err := parseLights(input)
	if err != nil {
		return "", "", err
	}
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
			return strconv.Itoa(id), "", nil
		}
	}
	return "", "", fmt.Errorf("grid has no unique center")
}
