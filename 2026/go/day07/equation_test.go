package day07

import (
	"maps"
	"reflect"
	"testing"
)

func TestSolveEquationsForBothEndpoints(t *testing.T) {
	rows, err := parseEquations("M is at 10,5\nM is between A and B\nB is +4,-2 from A")
	if err != nil {
		t.Fatal(err)
	}
	got := solveEquations(rows)
	want := map[string]locationPoint{"M": {X: 10, Y: 5}, "A": {X: 8, Y: 6}, "B": {X: 12, Y: 4}}
	if !maps.Equal(got, want) {
		t.Errorf("points = %v, want %v", got, want)
	}
}

func TestSolveEquationsWithFreeEndpoints(t *testing.T) {
	rows, err := parseEquations("X is between Y and Z\nA is between Y and Z\nA is at 7,3")
	if err != nil {
		t.Fatal(err)
	}
	got := solveEquations(rows)
	want := map[string]locationPoint{"A": {X: 7, Y: 3}, "X": {X: 7, Y: 3}}
	if !maps.Equal(got, want) {
		t.Errorf("determined points = %v, want %v", got, want)
	}
}

func TestEliminateNamedPoint(t *testing.T) {
	midpoint := equation{coefficients: map[string]int{"M": 2, "A": -1, "B": -1}}
	offset := equation{coefficients: map[string]int{"M": 1, "K": -1}, rightHandSide: locationPoint{X: 4, Y: -2}}

	got := midpoint.eliminate("M", offset)
	want := equation{coefficients: map[string]int{"K": 2, "A": -1, "B": -1}, rightHandSide: locationPoint{X: -8, Y: 4}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("after eliminating M, got %v, want %v", got, want)
	}
}

func TestScaleEquation(t *testing.T) {
	row := equation{coefficients: map[string]int{"M": 1, "K": -1}, rightHandSide: locationPoint{X: 4, Y: -2}}
	got := row.scale(-2)
	want := equation{coefficients: map[string]int{"M": -2, "K": 2}, rightHandSide: locationPoint{X: -8, Y: 4}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("scaled row = %v, want %v", got, want)
	}
}

func TestSubstituteKnownPoint(t *testing.T) {
	row := equation{coefficients: map[string]int{"A": -1, "B": 1}, rightHandSide: locationPoint{X: 4, Y: -2}}
	reduced := row.substitute("B", locationPoint{X: 12, Y: 4.5})
	name, point, ok := reduced.singlePoint()
	if !ok || name != "A" || point != (locationPoint{X: 8, Y: 6.5}) {
		t.Errorf("after substituting B, got %q at %v, known = %t; want A at (8, 6.5)", name, point, ok)
	}
}

func TestEquationDeterminesSinglePoint(t *testing.T) {
	row := equation{coefficients: map[string]int{"B": 2}, rightHandSide: locationPoint{X: 24, Y: 9}}
	name, point, ok := row.singlePoint()
	if !ok || name != "B" || point != (locationPoint{X: 12, Y: 4.5}) {
		t.Errorf("singlePoint() = %q, %v, %t; want B at (12, 4.5)", name, point, ok)
	}
}

func TestAddEquationsCancelsOppositeCoefficients(t *testing.T) {
	sum := equation{coefficients: map[string]int{"A": 1, "B": 1}, rightHandSide: locationPoint{X: 20, Y: 10}}
	difference := equation{coefficients: map[string]int{"A": -1, "B": 1}, rightHandSide: locationPoint{X: 4, Y: -2}}

	got := sum.add(difference)
	want := equation{coefficients: map[string]int{"B": 2}, rightHandSide: locationPoint{X: 24, Y: 8}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sum = %v, want %v", got, want)
	}
}

func TestParseEquationsInInputOrder(t *testing.T) {
	rows, err := parseEquations("M is between A and B\nA is at 7,3\nB is +4,-2 from A")
	if err != nil {
		t.Fatal(err)
	}
	want := []equation{
		{coefficients: map[string]int{"M": 2, "A": -1, "B": -1}},
		{coefficients: map[string]int{"A": 1}, rightHandSide: locationPoint{X: 7, Y: 3}},
		{coefficients: map[string]int{"B": 1, "A": -1}, rightHandSide: locationPoint{X: 4, Y: -2}},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("rows = %v, want %v", rows, want)
	}
}

func TestAtEquation(t *testing.T) {
	clue, err := parseLine("A is at 7,3")
	if err != nil {
		t.Fatal(err)
	}
	row := clue.atEquation()
	if !maps.Equal(row.coefficients, map[string]int{"A": 1}) {
		t.Errorf("coefficients = %v, want A: +1", row.coefficients)
	}
	if want := (locationPoint{X: 7, Y: 3}); row.rightHandSide != want {
		t.Errorf("right-hand side = %v, want %v", row.rightHandSide, want)
	}
}

func TestOffsetEquation(t *testing.T) {
	clue, err := parseLine("B is +4,-2 from A")
	if err != nil {
		t.Fatal(err)
	}
	row := clue.offsetEquation()
	if !maps.Equal(row.coefficients, map[string]int{"B": 1, "A": -1}) {
		t.Errorf("coefficients = %v, want B: +1, A: -1", row.coefficients)
	}
	if want := (locationPoint{X: 4, Y: -2}); row.rightHandSide != want {
		t.Errorf("right-hand side = %v, want %v", row.rightHandSide, want)
	}
}

func TestMidpointEquation(t *testing.T) {
	clue, err := parseLine("M is between A and B")
	if err != nil {
		t.Fatal(err)
	}
	row := clue.midpointEquation()
	if !maps.Equal(row.coefficients, map[string]int{"M": 2, "A": -1, "B": -1}) {
		t.Errorf("coefficients = %v, want M: +2, A: -1, B: -1", row.coefficients)
	}
	if row.rightHandSide != (locationPoint{}) {
		t.Errorf("right-hand side = %v, want (0,0)", row.rightHandSide)
	}
}
