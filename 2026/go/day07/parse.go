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
	name, description, ok := strings.Cut(line, " is ")
	if !ok || name == "" {
		return "", nil, fmt.Errorf("invalid location: %q", line)
	}
	if coordinates, ok := strings.CutPrefix(description, "at "); ok {
		point, err := parsePoint(coordinates)
		if err != nil {
			return "", nil, err
		}
		return name, func(lookupPoint) (geometry.Point2, error) {
			return point, nil
		}, nil
	}
	coordinates, from, ok := strings.Cut(description, " from ")
	if !ok || from == "" {
		return "", nil, fmt.Errorf("invalid offset location: %q", line)
	}
	offset, err := parsePoint(coordinates)
	if err != nil {
		return "", nil, err
	}
	return name, func(lookup lookupPoint) (geometry.Point2, error) {
		point, err := lookup(from)
		if err != nil {
			return geometry.Point2{}, err
		}
		return point.Step(geometry.Direction{DX: offset.X, DY: offset.Y}), nil
	}, nil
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
