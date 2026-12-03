package graph

import (
	"aoc2026/aoc/geometry"
	"math/big"
	"testing"
)

func TestCompleteEdgesPairTraversal(t *testing.T) {
	points := []geometry.Point3{{}, {X: 2}, {Z: 3}}
	for count := 0; count <= 1; count++ {
		if got := CompleteEdges(points[:count]); got != nil {
			t.Errorf("CompleteEdges with %d points = %v, want nil", count, got)
		}
	}

	got := CompleteEdges(points)
	want := []WeightedEdge{{0, 1, big.NewInt(4)}, {0, 2, big.NewInt(9)}, {1, 2, big.NewInt(13)}}
	if len(got) != len(want) {
		t.Fatalf("got %d edges, want %d", len(got), len(want))
	}
	for i, edge := range got {
		if edge.U != want[i].U || edge.V != want[i].V || edge.Weight.Cmp(want[i].Weight) != 0 {
			t.Errorf("edge %d = %v, want %v", i, edge, want[i])
		}
	}
}
