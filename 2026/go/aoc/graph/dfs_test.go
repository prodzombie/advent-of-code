package graph

import (
	"slices"
	"testing"
)

func TestDFSVisitOrder(t *testing.T) {
	edges := map[int][]int{0: {1, 2}, 1: {0, 3}, 2: {3}}
	got, err := DFS(0, func(node int) ([]int, error) { return edges[node], nil })
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{0, 1, 3, 2}; !slices.Equal(got, want) {
		t.Errorf("DFS = %v, want %v", got, want)
	}
}
