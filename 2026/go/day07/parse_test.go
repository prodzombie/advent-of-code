package day07

import (
	"testing"
	"time"
)

func TestParseLineAt(t *testing.T) {
	clue, err := parseLine("X is at 123,456")
	if err != nil {
		t.Fatal(err)
	}
	forward := clue.definitions()[0]
	name, locate := forward.name, forward.locate
	got, err := locate(nil)
	if err != nil {
		t.Fatal(err)
	}
	if name != "X" || got != (locationPoint{X: 123, Y: 456}) {
		t.Errorf("location = %s at %+v, want X at 123,456", name, got)
	}
}

func TestParseLineFrom(t *testing.T) {
	clue, err := parseLine("Y is -2,+8 from X")
	if err != nil {
		t.Fatal(err)
	}
	forward := clue.definitions()[0]
	name, locate := forward.name, forward.locate
	got, err := locate(func(reference string) (locationPoint, error) {
		if reference != "X" {
			t.Fatalf("lookup = %q, want X", reference)
		}
		return locationPoint{X: 123, Y: 456}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if name != "Y" || got != (locationPoint{X: 121, Y: 464}) {
		t.Errorf("location = %s at %+v, want Y at 121,464", name, got)
	}
}

func TestParseLineBetween(t *testing.T) {
	clue, err := parseLine("Z is between X and Y")
	if err != nil {
		t.Fatal(err)
	}
	forward := clue.definitions()[0]
	name, locate := forward.name, forward.locate
	got, err := locate(func(reference string) (locationPoint, error) {
		switch reference {
		case "X":
			return locationPoint{X: 123, Y: 456}, nil
		case "Y":
			return locationPoint{X: 121, Y: 464}, nil
		default:
			t.Fatalf("unexpected lookup %q", reference)
			return locationPoint{}, nil
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if name != "Z" || got != (locationPoint{X: 122, Y: 460}) {
		t.Errorf("location = %s at %+v, want Z at 122,460", name, got)
	}
}

func TestLocateBetweenStartsBothLookups(t *testing.T) {
	started := make(chan string, 2)
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		locateBetween("X", "Y")(func(name string) (locationPoint, error) {
			started <- name
			<-release
			return locationPoint{}, nil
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

func TestIndexMidpointClueByEveryName(t *testing.T) {
	index, err := parseInput("F is at 9960,13817\nSHOVEL is between F and C")
	if err != nil {
		t.Fatal(err)
	}
	if len(index["SHOVEL"]) != 1 || len(index["C"]) != 1 || len(index["F"]) != 2 {
		t.Fatal("expected the midpoint clue under SHOVEL, C, and alongside F's direct clue")
	}
	midpoint := index["SHOVEL"][0]
	if index["C"][0] != midpoint || index["F"][1] != midpoint || index["F"][0] == midpoint {
		t.Fatal("expected all three names to reference the same midpoint clue")
	}
}

func TestParseInputRepeatedName(t *testing.T) {
	definitions, err := parseInput("X is at 123,456\nX is at 121,464")
	if err != nil {
		t.Fatal(err)
	}
	want := []locationPoint{{X: 123, Y: 456}, {X: 121, Y: 464}}
	if len(definitions["X"]) != len(want) {
		t.Fatalf("got %d definitions for X, want %d", len(definitions["X"]), len(want))
	}
	for i, locate := range definitions.candidates("X") {
		got, err := locate(nil)
		if err != nil {
			t.Fatal(err)
		}
		if got != want[i] {
			t.Errorf("definition %d = %+v, want %+v", i, got, want[i])
		}
	}
}
