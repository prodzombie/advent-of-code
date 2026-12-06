package graph

import (
	"maps"
	"testing"
)

func TestDistancesFromFollowsOutgoingEdges(t *testing.T) {
	var g Graph[string]
	g.AddEdge("A", "B")
	g.AddEdge("B", "C")

	got := g.DistancesFrom("B")
	want := map[string]int{"B": 0, "C": 1}
	if !maps.Equal(got, want) {
		t.Errorf("DistancesFrom(B) = %v, want %v", got, want)
	}
}

func TestDistancesFrom(t *testing.T) {
	var g UndirectedGraph[string]
	g.AddEdge("A", "B")
	g.AddEdge("B", "C")
	g.AddEdge("A", "C")
	g.AddEdge("C", "D")
	g.AddNode("isolated")

	got := g.DistancesFrom("A")
	want := map[string]int{"A": 0, "B": 1, "C": 1, "D": 2}
	if !maps.Equal(got, want) {
		t.Errorf("DistancesFrom(A) = %v, want %v", got, want)
	}
}
