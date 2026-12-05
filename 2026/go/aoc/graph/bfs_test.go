package graph

import (
	"slices"
	"testing"
)

func TestBFSLayers(t *testing.T) {
	edges := map[int][]int{0: {1, 2}, 1: {0, 3}, 2: {3}}
	neighbors := func(node int) ([]int, error) { return edges[node], nil }
	search := NewBFS(0)
	for depth, want := range [][]int{{1, 2}, {3}, {}} {
		got, err := search.Advance(neighbors)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("depth %d: got %v, %v; want %v", depth+1, got, err, want)
		}
	}
}
