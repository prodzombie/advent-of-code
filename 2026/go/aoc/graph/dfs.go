package graph

// DFS returns the nodes reachable from start in depth-first preorder,
// following neighbors in the order supplied by the caller.
func DFS[N comparable](start N, neighbors func(N) ([]N, error)) ([]N, error) {
	stack := []N{start}
	seen := make(map[N]bool)
	var order []N
	for len(stack) > 0 {
		last := len(stack) - 1
		node := stack[last]
		stack = stack[:last]
		if seen[node] {
			continue
		}
		seen[node] = true
		order = append(order, node)

		adjacent, err := neighbors(node)
		if err != nil {
			return nil, err
		}
		for i := len(adjacent) - 1; i >= 0; i-- {
			stack = append(stack, adjacent[i])
		}
	}
	return order, nil
}
