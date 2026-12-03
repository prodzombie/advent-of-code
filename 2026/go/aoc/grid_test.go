package aoc

import "testing"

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
