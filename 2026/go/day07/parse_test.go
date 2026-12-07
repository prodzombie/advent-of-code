package day07

import (
	"testing"

	"aoc2026/aoc/geometry"
)

func TestParseLineAt(t *testing.T) {
	name, locate, err := parseLine("X is at 123,456")
	if err != nil {
		t.Fatal(err)
	}
	got, err := locate(nil)
	if err != nil {
		t.Fatal(err)
	}
	if name != "X" || got != (geometry.Point2{X: 123, Y: 456}) {
		t.Errorf("location = %s at %+v, want X at 123,456", name, got)
	}
}
