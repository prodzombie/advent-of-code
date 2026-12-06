package day06

import "testing"

func TestPartOneExample(t *testing.T) {
	const input = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
	got, _, err := Solve(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "6" {
		t.Errorf("part one = %q, want 6", got)
	}
}
