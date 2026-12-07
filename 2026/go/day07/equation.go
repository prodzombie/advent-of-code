package day07

import (
	"maps"
	"math/big"
)

type equation struct {
	coefficients  map[string]int
	rightHandSide locationPoint
}

type rationalRow struct {
	coefficients  map[string]*big.Rat
	rightHandSide [2]*big.Rat
}

func (row equation) rational() rationalRow {
	coefficients := make(map[string]*big.Rat, len(row.coefficients))
	for name, value := range row.coefficients {
		if value != 0 {
			coefficients[name] = big.NewRat(int64(value), 1)
		}
	}
	return rationalRow{
		coefficients: coefficients,
		rightHandSide: [2]*big.Rat{
			new(big.Rat).SetFloat64(row.rightHandSide.X),
			new(big.Rat).SetFloat64(row.rightHandSide.Y),
		},
	}
}

func (row rationalRow) normalize(pivot string) {
	divisor := new(big.Rat).Set(row.coefficients[pivot])
	for _, coefficient := range row.coefficients {
		coefficient.Quo(coefficient, divisor)
	}
	for _, axis := range row.rightHandSide {
		axis.Quo(axis, divisor)
	}
}

func (row rationalRow) eliminate(pivot string, source rationalRow) {
	factor := row.coefficients[pivot]
	if factor == nil {
		return
	}
	delete(row.coefficients, pivot)
	var product big.Rat
	for name, value := range source.coefficients {
		if name == pivot {
			continue
		}
		coefficient := row.coefficients[name]
		if coefficient == nil {
			coefficient = new(big.Rat)
			row.coefficients[name] = coefficient
		}
		coefficient.Sub(coefficient, product.Mul(factor, value))
		if coefficient.Sign() == 0 {
			delete(row.coefficients, name)
		}
	}
	for i, axis := range row.rightHandSide {
		axis.Sub(axis, product.Mul(factor, source.rightHandSide[i]))
	}
}

func solveEquations(input []equation) map[string]locationPoint {
	rows := make([]rationalRow, len(input))
	for i, row := range input {
		rows[i] = row.rational()
	}
	for i, row := range rows {
		var pivot string
		for name := range row.coefficients {
			if pivot == "" || name < pivot {
				pivot = name
			}
		}
		if pivot == "" {
			continue
		}
		row.normalize(pivot)
		for j := range rows {
			if j != i {
				rows[j].eliminate(pivot, row)
			}
		}
	}

	points := make(map[string]locationPoint)
	for _, row := range rows {
		if len(row.coefficients) == 1 {
			for name := range row.coefficients {
				x, _ := row.rightHandSide[0].Float64()
				y, _ := row.rightHandSide[1].Float64()
				points[name] = locationPoint{X: x, Y: y}
			}
		}
	}
	return points
}

func (row equation) eliminate(name string, pivot equation) equation {
	coefficient := row.coefficients[name]
	pivotCoefficient := pivot.coefficients[name]
	if coefficient == 0 || pivotCoefficient == 0 {
		return row
	}
	return row.scale(pivotCoefficient).add(pivot.scale(-coefficient))
}

func (row equation) scale(factor int) equation {
	coefficients := make(map[string]int, len(row.coefficients))
	for name, coefficient := range row.coefficients {
		if scaled := coefficient * factor; scaled != 0 {
			coefficients[name] = scaled
		}
	}
	return equation{
		coefficients: coefficients,
		rightHandSide: locationPoint{
			X: row.rightHandSide.X * float64(factor),
			Y: row.rightHandSide.Y * float64(factor),
		},
	}
}

func (row equation) substitute(name string, point locationPoint) equation {
	coefficient := float64(row.coefficients[name])
	row.coefficients = maps.Clone(row.coefficients)
	delete(row.coefficients, name)
	row.rightHandSide.X -= coefficient * point.X
	row.rightHandSide.Y -= coefficient * point.Y
	return row
}

func (row equation) singlePoint() (string, locationPoint, bool) {
	var name string
	var divisor float64
	for variable, coefficient := range row.coefficients {
		if coefficient == 0 {
			continue
		}
		if divisor != 0 {
			return "", locationPoint{}, false
		}
		name, divisor = variable, float64(coefficient)
	}
	if divisor == 0 {
		return "", locationPoint{}, false
	}
	return name, locationPoint{X: row.rightHandSide.X / divisor, Y: row.rightHandSide.Y / divisor}, true
}

func (row equation) add(other equation) equation {
	coefficients := make(map[string]int)
	for _, terms := range []map[string]int{row.coefficients, other.coefficients} {
		for name, coefficient := range terms {
			coefficients[name] += coefficient
			if coefficients[name] == 0 {
				delete(coefficients, name)
			}
		}
	}
	return equation{
		coefficients: coefficients,
		rightHandSide: locationPoint{
			X: row.rightHandSide.X + other.rightHandSide.X,
			Y: row.rightHandSide.Y + other.rightHandSide.Y,
		},
	}
}

func parseEquations(input string) ([]equation, error) {
	clues, err := parseClues(input)
	if err != nil {
		return nil, err
	}
	rows := make([]equation, len(clues))
	for i, clue := range clues {
		switch clue.kind {
		case atClue:
			rows[i] = clue.atEquation()
		case fromClue:
			rows[i] = clue.offsetEquation()
		case betweenClue:
			rows[i] = clue.midpointEquation()
		default:
			panic("unknown clue kind")
		}
	}
	return rows, nil
}

func (c *clue) atEquation() equation {
	return equation{coefficients: map[string]int{c.name: 1}, rightHandSide: c.point}
}

func (c *clue) offsetEquation() equation {
	coefficients := map[string]int{c.name: 1}
	coefficients[c.first]--
	return equation{coefficients: coefficients, rightHandSide: c.point}
}

func (c *clue) midpointEquation() equation {
	coefficients := map[string]int{c.name: 2}
	coefficients[c.first]--
	coefficients[c.second]--
	return equation{coefficients: coefficients}
}
