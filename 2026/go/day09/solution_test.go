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

func TestDeductionPass(t *testing.T) {
	for _, tc := range []struct {
		input string
		at    geometry.Point2
		want  rune
	}{
		{"...\n...\n...", geometry.Point2{}, 'F'},
		{"F.7\n...\n...", geometry.Point2{X: 1}, '-'},
		{"...\n...\n...", geometry.Point2{X: 1}, '.'},
	} {
		board, _ := deducePass(scan(tc.input))
		got, ok := board.CellAt(tc.at)
		if !ok || got.kind != tc.want || got.kind != '.' && got.edges != shapeEdges[tc.want] {
			t.Errorf("tile at %v after one pass over %q = %+v, want %c", tc.at, tc.input, got, tc.want)
		}
	}
}

func TestDeductionPassReportsChanges(t *testing.T) {
	board := scan("...\n...\n...")
	// The corners resolve first, then the sides. Only center edges change on pass three.
	for i, want := range []bool{true, true, true, false} {
		next, changed := deducePass(board)
		if changed != want {
			t.Fatalf("pass %d: changed = %t, want %t", i+1, changed, want)
		}
		board = next
	}
}

const exampleInput = `...#..
......
F...F.
L..7..
......
...#..
`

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
