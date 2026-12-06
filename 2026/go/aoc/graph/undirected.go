package graph

import "slices"

// UndirectedGraph stores each neighbor once. Its zero value is empty.
type UndirectedGraph[N comparable] struct {
	nodes Graph[N]
}

func (g *UndirectedGraph[N]) AddNode(node N) {
	g.nodes.AddNode(node)
}

func (g *UndirectedGraph[N]) AddEdge(a, b N) {
	if slices.Contains(g.nodes.adjacency[a], b) {
		return
	}
	g.nodes.AddEdge(a, b)
	if a != b {
		g.nodes.AddEdge(b, a)
	}
}

func (g *UndirectedGraph[N]) Neighbors(node N) ([]N, bool) {
	return g.nodes.Neighbors(node)
}

func (g *UndirectedGraph[N]) NodeCount() int {
	return g.nodes.NodeCount()
}

// Nodes returns all node IDs in unspecified order.
func (g *UndirectedGraph[N]) Nodes() []N {
	nodes := make([]N, 0, g.NodeCount())
	for node := range g.nodes.adjacency {
		nodes = append(nodes, node)
	}
	return nodes
}

// DistancesFrom returns the shortest edge counts from start to reachable nodes.
// The start node must belong to the graph.
func (g *UndirectedGraph[N]) DistancesFrom(start N) map[N]int {
	distance := map[N]int{start: 0}
	search := NewBFS(start)
	neighbors := func(node N) ([]N, error) {
		return g.nodes.adjacency[node], nil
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
