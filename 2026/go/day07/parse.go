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

type lookupPoint func(string) (locationPoint, error)

type locatePoint func(lookupPoint) (locationPoint, error)

type definition struct {
	name   string
	locate locatePoint
}

type clue struct {
	definitions []definition
}

type clueIndex map[string][]*clue

func parseInput(input string) (clueIndex, error) {
	index := make(clueIndex)
	for _, line := range parse.NonEmptyLinesFromString(input) {
		definitions, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("parse definition %q: %w", line, err)
		}
		entry := &clue{definitions: definitions}
		for _, def := range definitions {
			entries := index[def.name]
			if len(entries) == 0 || entries[len(entries)-1] != entry {
				index[def.name] = append(entries, entry)
			}
		}
	}
	return index, nil
}

func (index clueIndex) candidates(name string) []locatePoint {
	var forward, backward []locatePoint
	for _, entry := range index[name] {
		for i, def := range entry.definitions {
			if def.name != name {
				continue
			}
			if i == 0 {
				forward = append(forward, def.locate)
			} else {
				backward = append(backward, def.locate)
			}
		}
	}
	return append(forward, backward...)
}

func parseLine(line string) ([]definition, error) {
	name, description, ok := strings.Cut(line, " is ")
	if !ok || name == "" {
		return nil, fmt.Errorf("invalid location: %q", line)
	}
	if coordinates, ok := strings.CutPrefix(description, "at "); ok {
		point, err := parsePoint(coordinates)
		if err != nil {
			return nil, err
		}
		return []definition{{name, locateAt(point)}}, nil
	}
	if references, ok := strings.CutPrefix(description, "between "); ok {
		first, second, ok := strings.Cut(references, " and ")
		if !ok || first == "" || second == "" {
			return nil, fmt.Errorf("invalid midpoint location: %q", line)
		}
		return []definition{
			{name, locateBetween(first, second)},
			{first, locateEndpoint(name, second)},
			{second, locateEndpoint(name, first)},
		}, nil
	}
	coordinates, from, ok := strings.Cut(description, " from ")
	if !ok || from == "" {
		return nil, fmt.Errorf("invalid offset location: %q", line)
	}
	offset, err := parsePoint(coordinates)
	if err != nil {
		return nil, err
	}
	return []definition{
		{name, locateFrom(from, offset)},
		{from, locateFrom(name, locationPoint{X: -offset.X, Y: -offset.Y})},
	}, nil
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

func locateAt(point locationPoint) locatePoint {
	return func(lookupPoint) (locationPoint, error) {
		return point, nil
	}
}

func locateFrom(from string, offset locationPoint) locatePoint {
	return func(lookup lookupPoint) (locationPoint, error) {
		point, err := lookup(from)
		if err != nil {
			return locationPoint{}, err
		}
		return locationPoint{X: point.X + offset.X, Y: point.Y + offset.Y}, nil
	}
}

func locateBetween(first, second string) locatePoint {
	return locatePair(first, second, func(a, b locationPoint) (locationPoint, error) {
		return locationPoint{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2}, nil
	})
}

func locateEndpoint(midpoint, opposite string) locatePoint {
	return locatePair(midpoint, opposite, func(m, p locationPoint) (locationPoint, error) {
		return locationPoint{X: 2*m.X - p.X, Y: 2*m.Y - p.Y}, nil
	})
}

func locatePair(first, second string, combine func(locationPoint, locationPoint) (locationPoint, error)) locatePoint {
	return func(lookup lookupPoint) (locationPoint, error) {
		type result struct {
			point locationPoint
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
			return locationPoint{}, firstResult.err
		}
		if secondResult.err != nil {
			return locationPoint{}, secondResult.err
		}
		return combine(firstResult.point, secondResult.point)
	}
}
