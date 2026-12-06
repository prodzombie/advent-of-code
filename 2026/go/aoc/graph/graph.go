// Package graph provides directed and undirected graphs, traversal helpers,
// and utilities for constructing weighted edges between point pairs.
package graph

import (
	"aoc2026/aoc/geometry"
	"math/big"
	"slices"
)

type WeightedEdge struct {
	U, V   int
	Weight *big.Int
}

func CompareEdgeWeights(a, b WeightedEdge) int {
	return a.Weight.Cmp(b.Weight)
}

// ForEachPair visits all indices 0 <= i < j < count in lexicographic order.
func ForEachPair(count int, visit func(i, j int)) {
	for i := 0; i < count; i++ {
		for j := i + 1; j < count; j++ {
			visit(i, j)
		}
	}
}

// CompleteEdges connects each pair of distinct 3D point indices, weighting
// each edge by exact squared Euclidean distance. Edges are ordered by
// increasing U and then V, with U < V. Fewer than two points yield nil.
func CompleteEdges(points []geometry.Point3) []WeightedEdge {
	var edges []WeightedEdge
	ForEachPair(len(points), func(i, j int) {
		weight := points[i].SquaredDistance(points[j])
		edges = append(edges, WeightedEdge{U: i, V: j, Weight: weight})
	})
	return edges
}

type Edge[N any] struct {
	From, To N
}

// Graph is a directed graph. Its zero value is empty.
type Graph[N comparable] struct {
	adjacency map[N][]N
}

func (g *Graph[N]) AddNode(node N) {
	if g.adjacency == nil {
		g.adjacency = make(map[N][]N)
	}
	if _, ok := g.adjacency[node]; !ok {
		g.adjacency[node] = nil
	}
}

func (g *Graph[N]) AddEdge(from, to N) {
	g.AddNode(to)
	g.adjacency[from] = append(g.adjacency[from], to)
}

func FromEdges[N comparable](edges []Edge[N]) *Graph[N] {
	g := new(Graph[N])
	for _, edge := range edges {
		g.AddEdge(edge.From, edge.To)
	}
	return g
}

// Neighbors returns the outgoing edges in insertion order, including duplicates.
func (g *Graph[N]) Neighbors(node N) ([]N, bool) {
	neighbors, ok := g.adjacency[node]
	return slices.Clone(neighbors), ok
}

func (g *Graph[N]) NodeCount() int { return len(g.adjacency) }

// DistancesFrom returns the shortest edge counts from start to reachable nodes.
// The start node must belong to the graph.
func (g *Graph[N]) DistancesFrom(start N) map[N]int {
	distance := map[N]int{start: 0}
	search := NewBFS(start)
	neighbors := func(node N) ([]N, error) {
		return g.adjacency[node], nil
	}
	for depth := 1; ; depth++ {
		layer, _ := search.Advance(neighbors)
		if len(layer) == 0 {
			return distance
		}
		for _, node := range layer {
			distance[node] = depth
		}
	}
}
