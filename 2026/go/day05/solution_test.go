package day05

import "testing"

func TestPartTwoDoublingAt8192(t *testing.T) {
	buttons, err := parseButtons("[*2]")
	if err != nil {
		t.Fatal(err)
	}
	press := fourDigitButton(buttons[0])
	display := 4096
	for i, want := range []int{8192, 8192} {
		display, err = press(display)
		if err != nil {
			t.Fatal(err)
		}
		if display != want {
			t.Fatalf("after press %d: display = %d, want %d", i+1, display, want)
		}
	}
}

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

func TestPartTwoSumBeyondThreePresses(t *testing.T) {
	_, got, err := Solve("[1]")
	if err != nil {
		t.Fatal(err)
	}
	if got != "1234" {
		t.Errorf("part two = %q, want 1234", got)
	}
}
