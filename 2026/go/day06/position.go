package day06

import (
	"fmt"

	"aoc2026/aoc/geometry"
)

func gridCorners(lights *lightGraph) ([]int, error) {
	var corners []int
	for _, id := range lights.Nodes() {
		neighbors, _ := lights.Neighbors(id)
		if len(neighbors) == 2 {
			corners = append(corners, id)
		}
	}
	if len(corners) != 4 {
		return nil, fmt.Errorf("expected four corners, found %d", len(corners))
	}
	return corners, nil
}

func cornerDistances(lights *lightGraph) (map[int]int, map[int]int, int, error) {
	corners, err := gridCorners(lights)
	if err != nil {
		return nil, nil, 0, err
	}
	fromA := lights.DistancesFrom(corners[0])
	if len(fromA) != lights.NodeCount() {
		return nil, nil, 0, fmt.Errorf("light grid is disconnected")
	}
	b := corners[1]
	for _, corner := range corners[2:] {
		if fromA[corner] < fromA[b] {
			b = corner
		}
	}
	return fromA, lights.DistancesFrom(b), fromA[b], nil
}

func temporaryPosition(distanceA, distanceB, width int) geometry.Point2 {
	// With A at (0,0) and B at (width,0), the distances are x+y and width-x+y.
	x := (distanceA - distanceB + width) / 2
	return geometry.Point2{X: x, Y: distanceA - x}
}

func alignPosition(fromA, fromB map[int]int, width int, anchors map[int]geometry.Point2, target int) (geometry.Point2, error) {
	points := make(map[int]geometry.Point2, len(anchors))
	for id := range anchors {
		if distanceA, ok := fromA[id]; ok {
			points[id] = temporaryPosition(distanceA, fromB[id], width)
		}
	}
	targetPoint := temporaryPosition(fromA[target], fromB[target], width)
	return alignPoints(points, anchors, targetPoint)
}

func alignPoints(points, anchors map[int]geometry.Point2, targetPoint geometry.Point2) (geometry.Point2, error) {
	origin, anchored := anchors[1]
	if !anchored {
		return geometry.Point2{}, fmt.Errorf("missing anchor for light 1")
	}
	if len(points) != len(anchors) {
		return geometry.Point2{}, fmt.Errorf("no grid orientation matches the anchors")
	}
	for _, flip := range []int{1, -1} {
		for turns := 0; turns < 4; turns++ {
			transform := func(p geometry.Point2) geometry.Point2 {
				d := geometry.Direction{DX: flip * (p.X - points[1].X), DY: p.Y - points[1].Y}
				return origin.Step(d.Rotate(turns))
			}
			matches := true
			for id, want := range anchors {
				if transform(points[id]) != want {
					matches = false
					break
				}
			}
			if matches {
				return transform(targetPoint), nil
			}
		}
	}
	return geometry.Point2{}, fmt.Errorf("no grid orientation matches the anchors")
}
