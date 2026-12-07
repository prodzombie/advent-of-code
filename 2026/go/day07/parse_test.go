package day07

import "testing"

func TestParseInputRepeatedName(t *testing.T) {
	clues, err := parseClues("X is at 123,456\nX is at 121,464")
	if err != nil {
		t.Fatal(err)
	}
	want := []locationPoint{{X: 123, Y: 456}, {X: 121, Y: 464}}
	if len(clues) != len(want) {
		t.Fatalf("got %d clues, want %d", len(clues), len(want))
	}
	for i, clue := range clues {
		if clue.name != "X" || clue.point != want[i] {
			t.Errorf("clue %d = %+v, want X at %v", i, clue, want[i])
		}
	}
}
