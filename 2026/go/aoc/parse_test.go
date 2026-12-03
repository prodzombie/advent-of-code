package aoc

import (
	"slices"
	"testing"
)

func TestTrimLines(t *testing.T) {
	input := []string{"\tA B\r", " ", "\u00a0C\n"}
	original := slices.Clone(input)
	if got := TrimLines(input); !slices.Equal(got, []string{"A B", "", "\u00a0C"}) {
		t.Errorf("TrimLines returned %q", got)
	}
	if !slices.Equal(input, original) {
		t.Errorf("TrimLines changed input to %q", input)
	}
}
