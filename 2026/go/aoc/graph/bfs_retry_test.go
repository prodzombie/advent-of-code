package graph

import (
	"errors"
	"slices"
	"testing"
)

func TestBFSAdvanceRetryAfterPartialProgress(t *testing.T) {
	search := NewBFS(0)
	edges := map[int][]int{0: {1, 2}}
	neighbors := func(node int) ([]int, error) { return edges[node], nil }

	if got, err := search.Advance(neighbors); err != nil || !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("initial layer: got %v, %v; want [1 2], nil", got, err)
	}

	retryErr := errors.New("temporary neighbor lookup failure")
	failed := false
	neighbors = func(node int) ([]int, error) {
		if node == 1 {
			return []int{3}, nil
		}
		if !failed {
			failed = true
			return nil, retryErr
		}
		return []int{3}, nil
	}

	if got, err := search.Advance(neighbors); !errors.Is(err, retryErr) || got != nil {
		t.Fatalf("failed advance: got %v, %v; want nil, %v", got, err, retryErr)
	}

	got, err := search.Advance(neighbors)
	if err != nil || !slices.Equal(got, []int{3}) {
		t.Fatalf("retried layer: got %v, %v; want [3], nil", got, err)
	}
}
