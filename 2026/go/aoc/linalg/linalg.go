// Package linalg provides exact linear algebra helpers using arbitrary-precision
// integer inputs.
package linalg

import (
	"errors"
	"math/big"
)

// GaussianElimination solves an augmented matrix without changing it.
// Each row contains variables coefficients followed by its right-hand side.
// Free variables are fixed at zero. If that assignment produces a negative
// or fractional value, GaussianElimination returns an error even if another
// assignment would yield a nonnegative integer solution.
func GaussianElimination(variables int, matrix [][]*big.Int) ([]*big.Int, error) {
	if variables < 0 {
		return nil, errors.New("negative variable count")
	}
	rows := make([][]big.Rat, len(matrix))
	for i, row := range matrix {
		if len(row) == 0 || len(row)-1 != variables {
			return nil, errors.New("invalid augmented matrix dimensions")
		}
		rows[i] = make([]big.Rat, len(row))
		for j, value := range row {
			if value == nil {
				return nil, errors.New("nil augmented matrix entry")
			}
			rows[i][j].SetInt(value)
		}
	}

	var pivots []int
	for col := 0; col < variables && len(pivots) < len(rows); col++ {
		next := len(pivots)
		pivot := next
		for pivot < len(rows) && rows[pivot][col].Sign() == 0 {
			pivot++
		}
		if pivot == len(rows) {
			continue
		}

		rows[next], rows[pivot] = rows[pivot], rows[next]
		leading := rows[next]
		pivots = append(pivots, col)
		for _, row := range rows[next+1:] {
			if row[col].Sign() == 0 {
				continue
			}
			var factor, product big.Rat
			factor.Quo(&row[col], &leading[col])
			for j := col; j <= variables; j++ {
				product.Mul(&factor, &leading[j])
				row[j].Sub(&row[j], &product)
			}
		}
	}

	for _, row := range rows[len(pivots):] {
		if row[variables].Sign() != 0 {
			return nil, errors.New("inconsistent system")
		}
	}

	solution := make([]*big.Int, variables)
	for i := range solution {
		solution[i] = new(big.Int)
	}
	for i := len(pivots) - 1; i >= 0; i-- {
		col, row := pivots[i], rows[i]
		var value, term big.Rat
		value.Set(&row[variables])
		for j := col + 1; j < variables; j++ {
			term.SetInt(solution[j])
			term.Mul(&term, &row[j])
			value.Sub(&value, &term)
		}
		value.Quo(&value, &row[col])
		if !value.IsInt() || value.Sign() < 0 {
			return nil, errors.New("expected a nonnegative integer solution")
		}
		solution[col].Set(value.Num())
	}
	return solution, nil
}
