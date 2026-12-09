package day09

import (
	"testing"

	"aoc2026/aoc/geometry"
)

func TestChooseTheTurnThatKeepsBothHalvesConnected(t *testing.T) {
	board, ok := repair(scan("F..7\nL..J"))
	if !ok {
		t.Fatal("expected a single loop")
	}
	for _, row := range []int{0, 1} {
		for _, column := range []int{1, 2} {
			got, _ := board.CellAt(geometry.Point2{X: column, Y: row})
			if got.kind != '-' {
				t.Fatalf("shape at (%d,%d) = %c, want -", column, row, got.kind)
			}
		}
	}
}

func TestCloseLoopAfterVisitingEveryTrace(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  bool
	}{
		{"F7\nLJ", true},
		{"F7F7\nLJLJ", false},
	} {
		_, ok := repair(scan(tc.input))
		if ok != tc.want {
			t.Errorf("repair(%q) succeeded = %t, want %t", tc.input, ok, tc.want)
		}
	}
}
