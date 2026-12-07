package day07

import (
	"fmt"
	"strconv"
	"strings"

	"aoc2026/aoc/parse"
)

type locationPoint struct {
	X, Y float64
}

func (p locationPoint) String() string {
	return strconv.FormatFloat(p.X, 'f', -1, 64) + "," + strconv.FormatFloat(p.Y, 'f', -1, 64)
}

func parseEquations(input string) ([]equation, error) {
	lines := parse.NonEmptyLinesFromString(input)
	rows := make([]equation, 0, len(lines))
	for _, line := range lines {
		row, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("parse definition %q: %w", line, err)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func parseLine(line string) (equation, error) {
	name, description, ok := strings.Cut(line, " is ")
	if !ok || name == "" {
		return equation{}, fmt.Errorf("invalid location: %q", line)
	}
	if coordinates, ok := strings.CutPrefix(description, "at "); ok {
		point, err := parsePoint(coordinates)
		if err != nil {
			return equation{}, err
		}
		return equation{coefficients: map[string]int{name: 1}, rightHandSide: point}, nil
	}
	if references, ok := strings.CutPrefix(description, "between "); ok {
		first, second, ok := strings.Cut(references, " and ")
		if !ok || first == "" || second == "" {
			return equation{}, fmt.Errorf("invalid midpoint location: %q", line)
		}
		coefficients := map[string]int{name: 2}
		coefficients[first]--
		coefficients[second]--
		return equation{coefficients: coefficients}, nil
	}
	coordinates, from, ok := strings.Cut(description, " from ")
	if !ok || from == "" {
		return equation{}, fmt.Errorf("invalid offset location: %q", line)
	}
	offset, err := parsePoint(coordinates)
	if err != nil {
		return equation{}, err
	}
	coefficients := map[string]int{name: 1}
	coefficients[from]--
	return equation{coefficients: coefficients, rightHandSide: offset}, nil
}

func parsePoint(coordinates string) (locationPoint, error) {
	xText, yText, _ := strings.Cut(coordinates, ",")
	x, err := strconv.Atoi(xText)
	if err != nil {
		return locationPoint{}, fmt.Errorf("invalid X coordinate: %w", err)
	}
	y, err := strconv.Atoi(yText)
	if err != nil {
		return locationPoint{}, fmt.Errorf("invalid Y coordinate: %w", err)
	}
	return locationPoint{X: float64(x), Y: float64(y)}, nil
}
