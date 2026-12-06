package day06

import (
	"fmt"

	"aoc2026/aoc/geometry"
)

func distances(lights *lightGraph, start int) map[int]int {
	distance := map[int]int{start: 0}
	queue := []int{start}
	for i := 0; i < len(queue); i++ {
		id := queue[i]
		neighbors, _ := lights.Neighbors(id)
		for _, next := range neighbors {
			if _, seen := distance[next]; !seen {
				distance[next] = distance[id] + 1
				queue = append(queue, next)
			}
		}
	}
	return distance
}

func lightPosition(lights *lightGraph, anchors map[int]geometry.Point2, target int) (geometry.Point2, error) {
	ids := []int{target}
	for id := range anchors {
		ids = append(ids, id)
	}
	points, err := temporaryPositions(lights, ids)
	if err != nil {
		return geometry.Point2{}, err
	}
	return alignPosition(points, anchors, target)
}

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

func temporaryPositions(lights *lightGraph, ids []int) (map[int]geometry.Point2, error) {
	corners, err := gridCorners(lights)
	if err != nil {
		return nil, err
	}
	fromA := distances(lights, corners[0])
	if len(fromA) != lights.NodeCount() {
		return nil, fmt.Errorf("light grid is disconnected")
	}
	b := corners[1]
	for _, corner := range corners[2:] {
		if fromA[corner] < fromA[b] {
			b = corner
		}
	}
	fromB := distances(lights, b)
	points := make(map[int]geometry.Point2)
	for _, id := range ids {
		a, ok := fromA[id]
		if !ok {
			return nil, fmt.Errorf("missing light %d", id)
		}
		// With A at (0,0) and B at (width,0) a=x+y and b=width-x+y.
		x := (a - fromB[id] + fromA[b]) / 2
		points[id] = geometry.Point2{X: x, Y: a - x}
	}
	return points, nil
}

func alignPosition(points, anchors map[int]geometry.Point2, target int) (geometry.Point2, error) {
	origin, anchored := anchors[1]
	if !anchored {
		return geometry.Point2{}, fmt.Errorf("missing anchor for light 1")
	}
	for _, flip := range []int{1, -1} {
		for turns := 0; turns < 4; turns++ {
			transform := func(p geometry.Point2) geometry.Point2 {
				d := geometry.Direction{DX: flip * (p.X - points[1].X), DY: p.Y - points[1].Y}
				return origin.Step(d.Rotate(turns))
			}
			matches := true
			for id, want := range anchors {
				if p, ok := points[id]; !ok || transform(p) != want {
					matches = false
					break
				}
			}
			if matches {
				return transform(points[target]), nil
			}
		}
	}
	return geometry.Point2{}, fmt.Errorf("no grid orientation matches the anchors")
}
