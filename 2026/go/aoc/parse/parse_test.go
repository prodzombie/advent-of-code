package parse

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

func TestNonEmptyLines(t *testing.T) {
	input := []string{"", " ", " B", ""}
	original := slices.Clone(input)
	if got := NonEmptyLines(input); !slices.Equal(got, []string{" ", " B"}) {
		t.Errorf("NonEmptyLines returned %q", got)
	}
	if !slices.Equal(input, original) {
		t.Errorf("NonEmptyLines changed input to %q", input)
	}
}

func TestNonEmptyLinesFromStringTrimsBeforeFiltering(t *testing.T) {
	if got := NonEmptyLinesFromString(" A B\r\n \t\nC\n"); !slices.Equal(got, []string{"A B", "C"}) {
		t.Errorf("NonEmptyLinesFromString returned %q", got)
	}
	if got := NonEmptyLinesFromString(" \t\n"); got != nil {
		t.Errorf("NonEmptyLinesFromString returned %q, want nil", got)
	}
}
