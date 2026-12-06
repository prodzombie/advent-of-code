package dsu

import (
	"slices"
	"testing"
)

func TestRepeatedUnionPreservesComponentSizes(t *testing.T) {
	sets := New(4)
	sets.Unite(3, 0)
	sets.Unite(2, 3)
	if sets.Unite(0, 2) {
		t.Fatal("Unite reported merging two members of the same component")
	}
	if got := sets.RootSizes(); !slices.Equal(got, []int{3, 1}) {
		t.Errorf("RootSizes() = %v, want [3 1]", got)
	}
}
