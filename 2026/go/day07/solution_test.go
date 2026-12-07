package day07

import (
	"errors"
	"testing"
)

func TestSeedFrontierFromDirectClues(t *testing.T) {
	index, err := parseInput("B is +1,-2 from A\nA is at 0,0\nF is at 9,7\nA is at 0,0")
	if err != nil {
		t.Fatal(err)
	}
	seen, frontier, err := seedFrontier(index)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]locationPoint{"A": {}, "F": {X: 9, Y: 7}}
	if len(seen) != len(want) || len(frontier) != len(want) {
		t.Fatalf("seen = %v, frontier = %v, want only A and F", seen, frontier)
	}
	for _, name := range frontier {
		point, known := seen[name]
		expected, pending := want[name]
		if !known || !pending || point != expected {
			t.Fatalf("unexpected frontier entry %q at %+v", name, point)
		}
		delete(want, name)
	}
}

func TestExpandFrontierEntry(t *testing.T) {
	const input = `B is +17,-161 from A
B is +17,-161 from A
D is between A and E
C is +1,+1 from B`
	index, err := parseInput(input)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]locationPoint{"A": {X: 10606, Y: 13707}}
	added, err := expandFrontier("A", index, seen)
	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 1 || added[0] != "B" {
		t.Fatalf("new frontier entries = %v, want [B]", added)
	}
	if len(seen) != 2 || seen["B"] != (locationPoint{X: 10623, Y: 13546}) {
		t.Errorf("seen after processing A = %v, want A and B at 10623,13546", seen)
	}
}

func TestResolveFrontierFollowsNewEntries(t *testing.T) {
	index, err := parseInput("X is +0,-2 from B\nB is +3,+0 from SHOVEL\nSHOVEL is at 1,4")
	if err != nil {
		t.Fatal(err)
	}
	seen, err := resolveFrontier(index)
	if err != nil {
		t.Fatal(err)
	}
	if got, known := seen["X"]; !known || got != (locationPoint{X: 4, Y: 2}) {
		t.Errorf("X = %+v, known = %v, want (4,2)", got, known)
	}
}

func TestLookupKnownPoint(t *testing.T) {
	want := locationPoint{X: 9960, Y: 13817}
	requests := make(chan pointRequest)
	go serveKnownPoints(map[string]locationPoint{"F": want}, requests, nil)
	defer close(requests)

	reply := make(chan pointReply)
	requests <- pointRequest{name: "F", reply: reply}
	got := <-reply
	if !got.found || got.point != want {
		t.Errorf("lookup F = %+v, want %+v present", got, want)
	}
}

func TestStoreCalculatedPoint(t *testing.T) {
	requests := make(chan pointRequest)
	calculated := make(chan calculatedPoint)
	go serveKnownPoints(make(map[string]locationPoint), requests, calculated)
	defer close(requests)

	reply := make(chan pointReply)
	requests <- pointRequest{name: "F", reply: reply}
	if got := <-reply; got.found {
		t.Fatal("found F before it was stored")
	}

	origin := locationPoint{}
	calculated <- calculatedPoint{name: "F", point: origin}
	requests <- pointRequest{name: "F", reply: reply}
	if got := <-reply; !got.found || got.point != origin {
		t.Errorf("lookup F = %+v, want the stored origin", got)
	}
}

func TestConcurrentLookupSharesCalculatedPoint(t *testing.T) {
	requests := make(chan pointRequest)
	calculated := make(chan calculatedPoint)
	go serveKnownPoints(make(map[string]locationPoint), requests, calculated)
	defer close(requests)

	first := make(chan pointReply)
	requests <- pointRequest{name: "F", reply: first}
	if got := <-first; got.found {
		t.Fatal("expected the first requester to calculate F")
	}

	second := make(chan pointReply, 1)
	requests <- pointRequest{name: "F", reply: second}
	want := locationPoint{X: 9960, Y: 13817}
	calculated <- calculatedPoint{name: "F", point: want}
	if got := <-second; !got.found || got.point != want {
		t.Errorf("second lookup = %+v, want the first requester's result %+v", got, want)
	}
}

func TestConcurrentLookupSharesCalculationError(t *testing.T) {
	requests := make(chan pointRequest)
	calculated := make(chan calculatedPoint)
	go serveKnownPoints(make(map[string]locationPoint), requests, calculated)
	defer close(requests)

	first := make(chan pointReply)
	requests <- pointRequest{name: "F", reply: first}
	<-first
	second := make(chan pointReply, 1)
	requests <- pointRequest{name: "F", reply: second}

	want := errors.New("unknown reference")
	calculated <- calculatedPoint{name: "F", err: want}
	if got := <-second; got.found || !errors.Is(got.err, want) {
		t.Fatalf("waiting lookup = %+v, want the calculation error", got)
	}
	requests <- pointRequest{name: "F", reply: first}
	if got := <-first; got.found || got.err != nil {
		t.Errorf("lookup after error = %+v, want a cache miss", got)
	}
}

func TestRefuseReciprocalWait(t *testing.T) {
	requests := make(chan pointRequest)
	calculated := make(chan calculatedPoint)
	go serveKnownPoints(make(map[string]locationPoint), requests, calculated)
	defer close(requests)

	reply := make(chan pointReply)
	for _, name := range []string{"C", "D"} {
		requests <- pointRequest{name: name, reply: reply}
		<-reply
	}
	waiting := make(chan pointReply, 1)
	requests <- pointRequest{requester: "C", name: "D", reply: waiting}
	requests <- pointRequest{requester: "D", name: "C", reply: reply}
	if got := <-reply; got.err == nil {
		t.Fatal("D's request for C should be refused while C waits for D")
	}
	want := locationPoint{X: 10, Y: 20}
	calculated <- calculatedPoint{name: "D", point: want}
	if got := <-waiting; got.err != nil || !got.found || got.point != want {
		t.Errorf("C's original wait returned %+v, want %+v", got, want)
	}
}

func TestRefuseIndirectWaitCycle(t *testing.T) {
	requests := make(chan pointRequest)
	done := make(chan struct{})
	go func() {
		serveKnownPoints(make(map[string]locationPoint), requests, nil)
		close(done)
	}()

	reply := make(chan pointReply)
	for _, request := range []pointRequest{
		{name: "A", reply: reply},
		{requester: "A", name: "B", reply: reply},
		{requester: "B", name: "C", reply: reply},
	} {
		requests <- request
		<-reply
	}

	closing := make(chan pointReply, 1)
	requests <- pointRequest{requester: "C", name: "A", reply: closing}
	close(requests)
	<-done
	select {
	case got := <-closing:
		if got.err == nil {
			t.Fatal("expected C's request for A to be refused")
		}
	default:
		t.Fatal("C's request for A is still waiting")
	}
}

func TestCachedLookupCalculatesPointOnce(t *testing.T) {
	requests := make(chan pointRequest)
	calculated := make(chan calculatedPoint)
	go serveKnownPoints(make(map[string]locationPoint), requests, calculated)
	defer close(requests)

	want := locationPoint{X: 9960, Y: 13817}
	calls := 0
	lookup := cachedLookup(requests, calculated, func(name string, _ lookupPoint) (locationPoint, error) {
		if name != "F" {
			t.Fatalf("calculating %q, want F", name)
		}
		calls++
		return want, nil
	})
	for i := 0; i < 2; i++ {
		got, err := lookup("F")
		if err != nil || got != want {
			t.Fatalf("lookup F = %+v, %v; want %+v, nil", got, err, want)
		}
	}
	if calls != 1 {
		t.Errorf("calculated F %d times, want once", calls)
	}
}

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
