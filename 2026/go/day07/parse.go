package day07

import (
	"fmt"
	"strconv"
	"strings"

	"aoc2026/aoc/geometry"
	"aoc2026/aoc/parse"
)

type lookupPoint func(string) (geometry.Point2, error)

type locatePoint func(lookupPoint) (geometry.Point2, error)

func parseInput(input string) (map[string][]locatePoint, error) {
	definitions := make(map[string][]locatePoint)
	for _, line := range parse.NonEmptyLinesFromString(input) {
		name, locate, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("parse definition %q: %w", line, err)
		}
		definitions[name] = append(definitions[name], locate)
	}
	return definitions, nil
}

func parseLine(line string) (string, locatePoint, error) {
	name, description, ok := strings.Cut(line, " is ")
	if !ok || name == "" {
		return "", nil, fmt.Errorf("invalid location: %q", line)
	}
	if coordinates, ok := strings.CutPrefix(description, "at "); ok {
		point, err := parsePoint(coordinates)
		if err != nil {
			return "", nil, err
		}
		return name, locateAt(point), nil
	}
	if references, ok := strings.CutPrefix(description, "between "); ok {
		first, second, ok := strings.Cut(references, " and ")
		if !ok || first == "" || second == "" {
			return "", nil, fmt.Errorf("invalid midpoint location: %q", line)
		}
		return name, locateBetween(name, first, second), nil
	}
	coordinates, from, ok := strings.Cut(description, " from ")
	if !ok || from == "" {
		return "", nil, fmt.Errorf("invalid offset location: %q", line)
	}
	offset, err := parsePoint(coordinates)
	if err != nil {
		return "", nil, err
	}
	return name, locateFrom(from, offset), nil
}

func parsePoint(coordinates string) (geometry.Point2, error) {
	xText, yText, _ := strings.Cut(coordinates, ",")
	x, err := strconv.Atoi(xText)
	if err != nil {
		return geometry.Point2{}, fmt.Errorf("invalid X coordinate: %w", err)
	}
	y, err := strconv.Atoi(yText)
	if err != nil {
		return geometry.Point2{}, fmt.Errorf("invalid Y coordinate: %w", err)
	}
	return geometry.Point2{X: x, Y: y}, nil
}

func locateAt(point geometry.Point2) locatePoint {
	return func(lookupPoint) (geometry.Point2, error) {
		return point, nil
	}
}

func locateFrom(from string, offset geometry.Point2) locatePoint {
	return func(lookup lookupPoint) (geometry.Point2, error) {
		point, err := lookup(from)
		if err != nil {
			return geometry.Point2{}, err
		}
		return point.Step(geometry.Direction{DX: offset.X, DY: offset.Y}), nil
	}
}

func locateBetween(name, first, second string) locatePoint {
	return func(lookup lookupPoint) (geometry.Point2, error) {
		type result struct {
			point geometry.Point2
			err   error
		}
		run := func(reference string, reply chan<- result) {
			point, err := lookup(reference)
			reply <- result{point: point, err: err}
		}
		left, right := make(chan result), make(chan result)
		go run(first, left)
		go run(second, right)

		firstResult, secondResult := <-left, <-right
		if firstResult.err != nil {
			return geometry.Point2{}, firstResult.err
		}
		if secondResult.err != nil {
			return geometry.Point2{}, secondResult.err
		}
		a, b := firstResult.point, secondResult.point
		if a.X&1 != b.X&1 || a.Y&1 != b.Y&1 {
			return geometry.Point2{}, fmt.Errorf("midpoint for %q has fractional coordinates", name)
		}
		return geometry.Point2{
			X: a.X/2 + b.X/2 + (a.X%2+b.X%2)/2,
			Y: a.Y/2 + b.Y/2 + (a.Y%2+b.Y%2)/2,
		}, nil
	}
}
