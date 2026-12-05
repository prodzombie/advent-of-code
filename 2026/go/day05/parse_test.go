package day05

import (
	"testing"
)

func TestParseButtons(t *testing.T) {
	got, err := parseButtons("[9] [*9] [/2] [1->9] [oct] [bksp]\n")
	if err != nil {
		t.Fatal(err)
	}
	want := []int{129, 108, 6, 92, 14, 1}
	if len(got) != len(want) {
		t.Fatalf("got %d buttons, want %d", len(got), len(want))
	}
	for i, press := range got {
		result, err := press(12)
		if err != nil || result != want[i] {
			t.Errorf("button %d applied to 12 = %d, %v; want %d", i, result, err, want[i])
		}
	}
}
