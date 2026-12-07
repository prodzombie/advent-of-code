package day07

import (
	"testing"
	"time"

	"aoc2026/aoc/geometry"
)

func TestParseLineAt(t *testing.T) {
	name, locate, err := parseLine("X is at 123,456")
	if err != nil {
		t.Fatal(err)
	}
	got, err := locate(nil)
	if err != nil {
		t.Fatal(err)
	}
	if name != "X" || got != (geometry.Point2{X: 123, Y: 456}) {
		t.Errorf("location = %s at %+v, want X at 123,456", name, got)
	}
}

func TestParseLineFrom(t *testing.T) {
	name, locate, err := parseLine("Y is -2,+8 from X")
	if err != nil {
		t.Fatal(err)
	}
	got, err := locate(func(reference string) (geometry.Point2, error) {
		if reference != "X" {
			t.Fatalf("lookup = %q, want X", reference)
		}
		return geometry.Point2{X: 123, Y: 456}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if name != "Y" || got != (geometry.Point2{X: 121, Y: 464}) {
		t.Errorf("location = %s at %+v, want Y at 121,464", name, got)
	}
}

func TestParseLineBetween(t *testing.T) {
	name, locate, err := parseLine("Z is between X and Y")
	if err != nil {
		t.Fatal(err)
	}
	got, err := locate(func(reference string) (geometry.Point2, error) {
		switch reference {
		case "X":
			return geometry.Point2{X: 123, Y: 456}, nil
		case "Y":
			return geometry.Point2{X: 121, Y: 464}, nil
		default:
			t.Fatalf("unexpected lookup %q", reference)
			return geometry.Point2{}, nil
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if name != "Z" || got != (geometry.Point2{X: 122, Y: 460}) {
		t.Errorf("location = %s at %+v, want Z at 122,460", name, got)
	}
}

func TestLocateBetweenStartsBothLookups(t *testing.T) {
	started := make(chan string, 2)
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		locateBetween("Z", "X", "Y")(func(name string) (geometry.Point2, error) {
			started <- name
			<-release
			return geometry.Point2{}, nil
		})
	}()
	defer func() {
		close(release)
		<-done
	}()

	pending := map[string]bool{"X": true, "Y": true}
	deadline := time.After(time.Second)
	for len(pending) > 0 {
		select {
		case name := <-started:
			delete(pending, name)
		case <-deadline:
			t.Fatalf("lookups still waiting to start: %v", pending)
		}
	}
}

func TestParseInput(t *testing.T) {
	definitions, err := parseInput("Y is -2,+8 from X\nX is at 123,456\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(definitions) != 2 || definitions["X"] == nil || definitions["Y"] == nil {
		t.Fatalf("got %d definitions, want functions keyed by X and Y", len(definitions))
	}
}

func TestParseInputRepeatedName(t *testing.T) {
	definitions, err := parseInput("X is at 123,456\nX is at 121,464")
	if err != nil {
		t.Fatal(err)
	}
	want := []geometry.Point2{{X: 123, Y: 456}, {X: 121, Y: 464}}
	if len(definitions["X"]) != len(want) {
		t.Fatalf("got %d definitions for X, want %d", len(definitions["X"]), len(want))
	}
	for i, locate := range definitions["X"] {
		got, err := locate(nil)
		if err != nil {
			t.Fatal(err)
		}
		if got != want[i] {
			t.Errorf("definition %d = %+v, want %+v", i, got, want[i])
		}
	}
}
