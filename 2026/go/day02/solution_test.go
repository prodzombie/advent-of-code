package day02

import "testing"

func TestSolveDay02(t *testing.T) {
	part1, part2, err := Solve(" rybryb\r\n")
	if err != nil || part1 != "16" || part2 != "32" {
		t.Fatalf("Solve = (%q, %q, %v), want (16, 32, nil)", part1, part2, err)
	}
}

func TestRearrangeProgram(t *testing.T) {
	track := []rune("roygbvroygbv")
	got, err := rearrangeProgram(track, 0, []rune("rybryb"))
	if err != nil || string(got) != "rrbbyy" {
		t.Fatalf("rearrangeProgram = (%q, %v), want (rrbbyy, nil)", string(got), err)
	}
}

func TestRearrangeProgramExcludesExhaustedInstructions(t *testing.T) {
	got, err := rearrangeProgram([]rune("ryrb"), 0, []rune("yyb"))
	if err != nil || string(got) != "byy" {
		t.Fatalf("rearrangeProgram = (%q, %v), want (byy, nil)", string(got), err)
	}
}
