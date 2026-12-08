package day08

import (
	"math"
	"testing"
)

func TestBlockBeforeLargeTriangularBoundary(t *testing.T) {
	const seedLength = 5
	const nextStep = 1 << 32
	const boundary = seedLength + (nextStep/2)*(nextStep-1)
	step, start := blockForIndex(seedLength, boundary-1)
	if step != nextStep-1 || start != boundary-(nextStep-1) {
		t.Fatalf("got step %d starting at %d, want step %d starting at %d", step, start, nextStep-1, boundary-(nextStep-1))
	}
}

func TestBlockForIndexAtMaxInt(t *testing.T) {
	const seedLength = 5
	const wantStep = 1 << 32
	const wantStart = seedLength + (wantStep/2)*(wantStep-1)
	step, start := blockForIndex(seedLength, math.MaxInt)
	if step != wantStep || start != wantStart {
		t.Fatalf("got step %d starting at %d, want step %d starting at %d", step, start, wantStep, wantStart)
	}
}

func TestBlockForIndexAtBoundary(t *testing.T) {
	for _, tc := range []struct{ target, step, start int }{
		{14, 4, 11},
		{15, 5, 15},
	} {
		step, start := blockForIndex(5, tc.target)
		if step != tc.step || start != tc.start {
			t.Errorf("blockForIndex(5, %d) = (%d, %d), want (%d, %d)", tc.target, step, start, tc.step, tc.start)
		}
	}
}

func TestSourceIndex(t *testing.T) {
	if got := sourceIndex(4, 11, 14); got != 3 {
		t.Errorf("sourceIndex(4, 11, 14) = %d, want 3", got)
	}
}

func TestPartTwoExample(t *testing.T) {
	input := "Seed: abcde\nPassword start: 60\nPassword length: 8\n"
	_, got, err := Solve(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "edebcaac" {
		t.Fatalf("part 2 = %q, want %q", got, "edebcaac")
	}
}

func TestSolveExample(t *testing.T) {
	input := "Seed: abcde\nPassword start: 60\nPassword length: 8\n"
	got, _, err := Solve(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "dceacbed" {
		t.Fatalf("part 1 = %q, want %q", got, "dceacbed")
	}
}
