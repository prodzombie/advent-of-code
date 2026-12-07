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

type clueKind string

const (
	atClue      clueKind = "at"
	fromClue    clueKind = "from"
	betweenClue clueKind = "between"
)

type clue struct {
	kind          clueKind
	name          string
	first, second string
	point         locationPoint
}

func parseClues(input string) ([]*clue, error) {
	var clues []*clue
	for _, line := range parse.NonEmptyLinesFromString(input) {
		entry, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("parse definition %q: %w", line, err)
		}
		clues = append(clues, entry)
	}
	return clues, nil
}

func parseLine(line string) (*clue, error) {
	name, description, ok := strings.Cut(line, " is ")
	if !ok || name == "" {
		return nil, fmt.Errorf("invalid location: %q", line)
	}
	if coordinates, ok := strings.CutPrefix(description, "at "); ok {
		point, err := parsePoint(coordinates)
		if err != nil {
			return nil, err
		}
		return &clue{kind: atClue, name: name, point: point}, nil
	}
	if references, ok := strings.CutPrefix(description, "between "); ok {
		first, second, ok := strings.Cut(references, " and ")
		if !ok || first == "" || second == "" {
			return nil, fmt.Errorf("invalid midpoint location: %q", line)
		}
		return &clue{kind: betweenClue, name: name, first: first, second: second}, nil
	}
	coordinates, from, ok := strings.Cut(description, " from ")
	if !ok || from == "" {
		return nil, fmt.Errorf("invalid offset location: %q", line)
	}
	offset, err := parsePoint(coordinates)
	if err != nil {
		return nil, err
	}
	return &clue{kind: fromClue, name: name, first: from, point: offset}, nil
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
