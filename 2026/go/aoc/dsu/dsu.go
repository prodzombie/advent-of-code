// Package dsu implements disjoint-set union for integer-indexed elements.
// It supports finding components, merging them, and querying their sizes.
package dsu

// DSU tracks disjoint sets of indices between zero and the initial count.
// Roots store the negated size of their set. Other entries store a parent index.
type DSU struct {
	entries []int
}

func New(count int) *DSU {
	if count < 0 {
		count = 0
	}
	entries := make([]int, count)
	for i := range entries {
		entries[i] = -1
	}
	return &DSU{entries: entries}
}

func (d *DSU) Find(node int) int {
	parent := d.entries[node]
	if parent < 0 {
		return node
	}
	root := d.Find(parent)
	d.entries[node] = root
	return root
}

// Unite joins two sets and reports whether they were distinct.
func (d *DSU) Unite(a, b int) bool {
	a, b = d.Find(a), d.Find(b)
	if a == b {
		return false
	}
	if d.entries[a] > d.entries[b] {
		a, b = b, a
	}
	d.entries[a] += d.entries[b]
	d.entries[b] = a
	return true
}

func (d *DSU) Size(node int) int {
	return -d.entries[d.Find(node)]
}

// RootSizes lists component sizes in order of their smallest member.
func (d *DSU) RootSizes() []int {
	var sizes []int
	seen := make([]bool, len(d.entries))
	for node := range d.entries {
		root := d.Find(node)
		if !seen[root] {
			seen[root] = true
			sizes = append(sizes, -d.entries[root])
		}
	}
	return sizes
}
