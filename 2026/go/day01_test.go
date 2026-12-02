package main

import "testing"

func TestSolveDay01(t *testing.T) {
	input := "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76\n"
	part1, part2, err := solveDay01(input)
	if err != nil || part1 != "186276" || part2 != "193050" {
		t.Fatalf("solveDay01 = (%q, %q, %v), want (186276, 193050, nil)", part1, part2, err)
	}
}

func TestSolveDay01PrefersSmallerValuesWhenFrequenciesTie(t *testing.T) {
	part1, part2, err := solveDay01("10\n4\n3\n2\n")
	if err != nil || part1 != "24" || part2 != "24" {
		t.Fatalf("solveDay01 = (%q, %q, %v), want (24, 24, nil)", part1, part2, err)
	}
}
