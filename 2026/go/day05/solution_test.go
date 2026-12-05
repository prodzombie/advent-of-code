package day05

import "testing"

func TestPartOneExample(t *testing.T) {
	const input = "[9] [*9] [/2] [1->9] [oct] [bksp]\n"
	got, _, err := Solve(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "4268" {
		t.Errorf("part one = %q, want 4268", got)
	}
}
