package day08

import "testing"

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
