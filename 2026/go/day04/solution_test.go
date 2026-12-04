package day04

import (
	"testing"
)

func TestPartOneExamples(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
	}{
		{"repeating", "rgbrgbrgbr", "3"},
		{"leading wildcard", "?rv", "2"},
		{"three fixed colors", "o??v???y", "5"},
		{"adjacent fixed colors", "??bg?v??", "4"},
		{"one fixed color", "??b?????", "1"},
		{"all wildcards", "???", "1"},
		{"all barcodes", "rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???\n", "16"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, _, err := Solve(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("part one = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPartTwoExample(t *testing.T) {
	const input = `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`
	_, got, err := Solve(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "16" {
		t.Errorf("part two = %q, want 16", got)
	}
}
