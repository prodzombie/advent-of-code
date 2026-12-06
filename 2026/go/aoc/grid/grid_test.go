package grid

import (
	"aoc2026/aoc/geometry"
	"testing"
)

func TestDirectionGroups(t *testing.T) {
	if got := CardinalDirections(); got != [4]geometry.Direction{{DX: 0, DY: -1}, {DX: 1, DY: 0}, {DX: 0, DY: 1}, {DX: -1, DY: 0}} {
		t.Errorf("cardinal directions = %v", got)
	}
	if got := DiagonalDirections(); got != [4]geometry.Direction{{DX: 1, DY: -1}, {DX: 1, DY: 1}, {DX: -1, DY: 1}, {DX: -1, DY: -1}} {
		t.Errorf("diagonal directions = %v", got)
	}
	if got := Directions(); got != [8]geometry.Direction{{DX: -1, DY: -1}, {DX: 0, DY: -1}, {DX: 1, DY: -1}, {DX: -1, DY: 0}, {DX: 1, DY: 0}, {DX: -1, DY: 1}, {DX: 0, DY: 1}, {DX: 1, DY: 1}} {
		t.Errorf("all directions = %v", got)
	}
}

func TestFindCell(t *testing.T) {
	grid := FromLines([]string{"", ".xx", "x"})
	if got, ok := FindCell(grid, 'x'); !ok || got != (geometry.Point2{X: 1, Y: 1}) {
		t.Errorf("first match = %v, %t; want {1 1}, true", got, ok)
	}
	if got, ok := FindCell(grid, 'z'); ok || got != (geometry.Point2{}) {
		t.Errorf("missing cell = %v, %t; want {0 0}, false", got, ok)
	}
}

func TestFromLinesPreservesCells(t *testing.T) {
	grid := FromLines([]string{" A", "", "éB"})
	for point, want := range map[geometry.Point2]rune{
		{X: 0, Y: 0}: ' ',
		{X: 1, Y: 0}: 'A',
		{X: 1, Y: 2}: 'B',
	} {
		if got, ok := grid.CellAt(point); !ok || got != want {
			t.Errorf("CellAt(%v) = %q, %t; want %q, true", point, got, ok, want)
		}
	}
}

func TestParseTrimsAndDiscardsEmptyLines(t *testing.T) {
	grid := Parse("  A B \r\n \t\nC\n")
	if width, height := grid.Dimensions(); width != 3 || height != 2 {
		t.Errorf("Dimensions() = (%d, %d); want (3, 2)", width, height)
	}
	for point, want := range map[geometry.Point2]rune{
		{X: 0, Y: 0}: 'A',
		{X: 1, Y: 0}: ' ',
		{X: 2, Y: 0}: 'B',
		{X: 0, Y: 1}: 'C',
	} {
		if got, ok := grid.CellAt(point); !ok || got != want {
			t.Errorf("CellAt(%v) = %q, %t; want %q, true", point, got, ok, want)
		}
	}
}
