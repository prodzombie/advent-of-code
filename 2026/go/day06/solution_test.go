package day06

import (
	"testing"

	"aoc2026/aoc/geometry"
)

const exampleInput = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

func TestPartOneExample(t *testing.T) {
	got, _, err := Solve(exampleInput)
	if err != nil {
		t.Fatal(err)
	}
	if got != "6" {
		t.Errorf("part one = %q, want 6", got)
	}
}

func TestPartTwoExample(t *testing.T) {
	lights, err := parseLights(exampleInput)
	if err != nil {
		t.Fatal(err)
	}
	anchors := map[int]geometry.Point2{
		1: {X: 11, Y: 20},
		2: {X: 10, Y: 22},
		3: {X: 12, Y: 20},
	}
	fromA, fromB, width, err := cornerDistances(lights)
	if err != nil {
		t.Fatal(err)
	}
	got, err := alignPosition(temporaryPositions(fromA, fromB, width), anchors, 7)
	if err != nil {
		t.Fatal(err)
	}
	want := geometry.Point2{X: 12, Y: 22}
	if got != want {
		t.Errorf("light 7 position = %v, want %v", got, want)
	}
}
