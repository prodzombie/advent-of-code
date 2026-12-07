package day07

import "testing"

func TestPartOneExample(t *testing.T) {
	const input = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
X is at 0,0`

	got, _, err := Solve(input)
	if err != nil {
		t.Fatal(err)
	}
	if want := "10185,13797"; got != want {
		t.Errorf("part one = %q, want %q", got, want)
	}
}

func TestSolveSharedMidpoint(t *testing.T) {
	const input = `SHOVEL is at 7,3
SHOVEL is between A and B
X is between A and B`
	partOne, partTwo, err := Solve(input)
	if err != nil {
		t.Fatal(err)
	}
	if partOne != "7,3" || partTwo != "7,3" {
		t.Errorf("got (%q, %q), want both midpoints at 7,3", partOne, partTwo)
	}
}

func TestSolveOffsetBackward(t *testing.T) {
	const input = `SHOVEL is at 10410,13777
SHOVEL is -91,+60 from X`
	_, got, err := Solve(input)
	if err != nil {
		t.Fatal(err)
	}
	if want := "10501,13717"; got != want {
		t.Errorf("X = %q, want %q", got, want)
	}
}

func TestSolveBetweenBackward(t *testing.T) {
	for _, endpoints := range []string{"X and F", "F and X"} {
		t.Run(endpoints, func(t *testing.T) {
			input := "SHOVEL is at 10185,13797\nF is at 9960,13817\nSHOVEL is between " + endpoints
			_, got, err := Solve(input)
			if err != nil {
				t.Fatal(err)
			}
			if want := "10410,13777"; got != want {
				t.Errorf("X = %q, want %q", got, want)
			}
		})
	}
}
