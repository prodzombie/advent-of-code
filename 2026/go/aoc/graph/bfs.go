package graph

// BFS tracks the current layer and all nodes discovered from a starting node.
type BFS[N comparable] struct {
	frontier []N
	seen     map[N]bool
}

func NewBFS[N comparable](start N) *BFS[N] {
	return &BFS[N]{frontier: []N{start}, seen: map[N]bool{start: true}}
}

// Advance returns newly discovered nodes one layer farther from the start.
// An empty layer means the search is exhausted. An error leaves the layer unchanged.
func (s *BFS[N]) Advance(neighbors func(N) ([]N, error)) ([]N, error) {
	var next []N
	for _, node := range s.frontier {
		adjacent, err := neighbors(node)
		if err != nil {
			for _, added := range next {
				delete(s.seen, added)
			}
			return nil, err
		}
		for _, target := range adjacent {
			if !s.seen[target] {
				s.seen[target] = true
				next = append(next, target)
			}
		}
	}
	s.frontier = next
	return next, nil
}
