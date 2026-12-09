package day09

import (
	"testing"

	"aoc2026/aoc/geometry"
)

func TestScanIncidentEdges(t *testing.T) {
	board := scan("...\n-.#\n")
	position := geometry.Point2{X: 1, Y: 1}
	got, ok := board.CellAt(position)
	want := tile{kind: '.', printingFactor: 1002, edges: [4]connection{undecided, forbidden, forbidden, required}}
	if !ok || got != want {
		t.Fatalf("tile at %v = %+v, present %t, want %+v", position, got, ok, want)
	}
}

func TestDeduceTile(t *testing.T) {
	for _, tc := range []struct {
		input string
		at    geometry.Point2
		want  rune
	}{
		{"...\n...\n...", geometry.Point2{}, 'F'},
		{"F.7\n...\n...", geometry.Point2{X: 1}, '-'},
		{"...\n...\n...", geometry.Point2{X: 1}, '.'},
	} {
		board := scan(tc.input)
		before, ok := board.CellAt(tc.at)
		got := deduceTile(board.CellAt, tc.at, before)
		if !ok || got.kind != tc.want || got.kind != '.' && got.edges != shapeEdges[tc.want] {
			t.Errorf("tile at %v after one pass over %q = %+v, want %c", tc.at, tc.input, got, tc.want)
		}
	}
}

func TestPropagationPreservesEdgeOnlyDeductions(t *testing.T) {
	board := propagate(scan("...\n...\n..."))
	center, ok := board.CellAt(geometry.Point2{X: 1, Y: 1})
	want := [4]connection{forbidden, forbidden, forbidden, forbidden}
	if !ok || center.kind != '.' || center.edges != want {
		t.Fatalf("center after propagation = %+v, want an unresolved tile with four forbidden edges", center)
	}
}

const exampleInput = `...#..
......
F...F.
L..7..
......
...#..
`

func TestPropagationRevisitsTileAfterNeighborChanges(t *testing.T) {
	board := propagate(scan("....\n....\n...."))
	at := geometry.Point2{X: 0, Y: 1}
	got, ok := board.CellAt(at)
	if !ok || got.kind != '|' || got.edges != shapeEdges['|'] {
		t.Fatalf("left edge after both corners resolve = %+v, want |", got)
	}
}

func TestPartOneExample(t *testing.T) {
	got, _, err := Solve(exampleInput)
	if err != nil {
		t.Fatal(err)
	}
	if got != "290521" {
		t.Fatalf("part 1 = %q, want %q", got, "290521")
	}
}

func TestPartTwoExample(t *testing.T) {
	_, got, err := Solve(exampleInput)
	if err != nil {
		t.Fatal(err)
	}
	if got != "662985" {
		t.Fatalf("part 2 = %q, want %q", got, "662985")
	}
}
