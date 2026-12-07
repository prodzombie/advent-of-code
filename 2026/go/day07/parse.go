package day07

import (
	"fmt"
	"strconv"
	"strings"

	"aoc2026/aoc/geometry"
)

type lookupPoint func(string) (geometry.Point2, error)

type locatePoint func(lookupPoint) (geometry.Point2, error)

func parseLine(line string) (string, locatePoint, error) {
	name, coordinates, ok := strings.Cut(line, " is at ")
	if !ok || name == "" {
		return "", nil, fmt.Errorf("invalid location: %q", line)
	}
	xText, yText, _ := strings.Cut(coordinates, ",")
	x, err := strconv.Atoi(xText)
	if err != nil {
		return "", nil, fmt.Errorf("invalid X coordinate: %w", err)
	}
	y, err := strconv.Atoi(yText)
	if err != nil {
		return "", nil, fmt.Errorf("invalid Y coordinate: %w", err)
	}
	point := geometry.Point2{X: x, Y: y}
	return name, func(lookupPoint) (geometry.Point2, error) {
		return point, nil
	}, nil
}
