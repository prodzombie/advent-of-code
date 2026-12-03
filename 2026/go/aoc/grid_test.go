package aoc

import "testing"

func TestDirectionGroups(t *testing.T) {
	if got := CardinalDirections(); got != [4]Direction{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
		t.Errorf("cardinal directions = %v", got)
	}
	if got := DiagonalDirections(); got != [4]Direction{{1, -1}, {1, 1}, {-1, 1}, {-1, -1}} {
		t.Errorf("diagonal directions = %v", got)
	}
	if got := Directions(); got != [8]Direction{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}} {
		t.Errorf("all directions = %v", got)
	}
}

func TestFindCell(t *testing.T) {
	grid := GridFromLines([]string{"", ".xx", "x"})
	if got, ok := FindCell(grid, 'x'); !ok || got != (Point2{1, 1}) {
		t.Errorf("first match = %v, %t; want {1 1}, true", got, ok)
	}
	if got, ok := FindCell(grid, 'z'); ok || got != (Point2{}) {
		t.Errorf("missing cell = %v, %t; want {0 0}, false", got, ok)
	}
}

func TestGridFromLinesPreservesCells(t *testing.T) {
	grid := GridFromLines([]string{" A", "", "éB"})
	for point, want := range map[Point2]rune{
		{0, 0}: ' ',
		{1, 0}: 'A',
		{1, 2}: 'B',
	} {
		if got, ok := grid.CellAt(point); !ok || got != want {
			t.Errorf("CellAt(%v) = %q, %t; want %q, true", point, got, ok, want)
		}
	}
}
