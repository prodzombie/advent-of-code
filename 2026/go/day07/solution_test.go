package day07

import (
	"errors"
	"testing"

	"aoc2026/aoc/geometry"
)

func TestLookupKnownPoint(t *testing.T) {
	want := geometry.Point2{X: 9960, Y: 13817}
	requests := make(chan pointRequest)
	go serveKnownPoints(map[string]geometry.Point2{"F": want}, requests, nil)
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
	go serveKnownPoints(make(map[string]geometry.Point2), requests, calculated)
	defer close(requests)

	reply := make(chan pointReply)
	requests <- pointRequest{name: "F", reply: reply}
	if got := <-reply; got.found {
		t.Fatal("found F before it was stored")
	}

	origin := geometry.Point2{}
	calculated <- calculatedPoint{name: "F", point: origin}
	requests <- pointRequest{name: "F", reply: reply}
	if got := <-reply; !got.found || got.point != origin {
		t.Errorf("lookup F = %+v, want the stored origin", got)
	}
}

func TestConcurrentLookupSharesCalculatedPoint(t *testing.T) {
	requests := make(chan pointRequest)
	calculated := make(chan calculatedPoint)
	go serveKnownPoints(make(map[string]geometry.Point2), requests, calculated)
	defer close(requests)

	first := make(chan pointReply)
	requests <- pointRequest{name: "F", reply: first}
	if got := <-first; got.found {
		t.Fatal("expected the first requester to calculate F")
	}

	second := make(chan pointReply, 1)
	requests <- pointRequest{name: "F", reply: second}
	want := geometry.Point2{X: 9960, Y: 13817}
	calculated <- calculatedPoint{name: "F", point: want}
	if got := <-second; !got.found || got.point != want {
		t.Errorf("second lookup = %+v, want the first requester's result %+v", got, want)
	}
}

func TestConcurrentLookupSharesCalculationError(t *testing.T) {
	requests := make(chan pointRequest)
	calculated := make(chan calculatedPoint)
	go serveKnownPoints(make(map[string]geometry.Point2), requests, calculated)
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

func TestCachedLookupCalculatesPointOnce(t *testing.T) {
	requests := make(chan pointRequest)
	calculated := make(chan calculatedPoint)
	go serveKnownPoints(make(map[string]geometry.Point2), requests, calculated)
	defer close(requests)

	want := geometry.Point2{X: 9960, Y: 13817}
	calls := 0
	lookup := cachedLookup(requests, calculated, func(name string) (geometry.Point2, error) {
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
D is between E and B`

	got, _, err := Solve(input)
	if err != nil {
		t.Fatal(err)
	}
	if want := "10185,13797"; got != want {
		t.Errorf("part one = %q, want %q", got, want)
	}
}
