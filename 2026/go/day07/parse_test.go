package day07

import "testing"

func TestParseInputRepeatedName(t *testing.T) {
	rows, err := parseEquations("X is at 123,456\nX is at 121,464")
	if err != nil {
		t.Fatal(err)
	}
	want := []locationPoint{{X: 123, Y: 456}, {X: 121, Y: 464}}
	if len(rows) != len(want) {
		t.Fatalf("got %d rows, want %d", len(rows), len(want))
	}
	for i, row := range rows {
		if len(row.coefficients) != 1 || row.coefficients["X"] != 1 || row.rightHandSide != want[i] {
			t.Errorf("row %d = %+v, want X at %v", i, row, want[i])
		}
	}
}
