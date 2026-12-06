package linalg

import (
	"math/big"
	"testing"
)

func TestGaussianElimination(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows [][]int64
		want string
	}{
		{"pivot and free variable", [][]int64{{0, 3, 5, 6}, {2, 1, 0, 8}}, "[3 2 0]"},
		{"inconsistent", [][]int64{{1, 0, 0, 2}, {1, 0, 0, 3}}, ""},
		{"fractional", [][]int64{{2, 0, 0, 3}}, ""},
		{"negative", [][]int64{{1, 0, 0, -1}}, ""},
		// x-y=-1 admits (0,1,0), but fixing free variables to zero gives x=-1.
		{"negative with free variables zero", [][]int64{{1, -1, 0, -1}}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			matrix := make([][]*big.Int, len(tc.rows))
			for i, row := range tc.rows {
				for _, value := range row {
					matrix[i] = append(matrix[i], big.NewInt(value))
				}
			}
			got, err := GaussianElimination(3, matrix)
			if tc.want == "" {
				if err == nil {
					t.Fatalf("got %v, want an error", got)
				}
				return
			}
			if err != nil || len(got) != 3 || got[0].Int64() != 3 || got[1].Int64() != 2 || got[2].Sign() != 0 {
				t.Fatalf("got %v, %v, want %s", got, err, tc.want)
			}
		})
	}
}
