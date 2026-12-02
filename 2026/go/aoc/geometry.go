package aoc

import "math/big"

type Point2 struct {
	X, Y int
}

type Point3 struct {
	X, Y, Z int
}

type Segment struct {
	Start, End Point2
}

// SquaredDistance returns the exact squared Euclidean distance.
func (p Point2) SquaredDistance(q Point2) *big.Int {
	distance := squaredDifference(p.X, q.X)
	return distance.Add(distance, squaredDifference(p.Y, q.Y))
}

// SquaredDistance returns the exact squared Euclidean distance.
func (p Point3) SquaredDistance(q Point3) *big.Int {
	distance := (Point2{p.X, p.Y}).SquaredDistance(Point2{q.X, q.Y})
	return distance.Add(distance, squaredDifference(p.Z, q.Z))
}

func squaredDifference(a, b int) *big.Int {
	difference := big.NewInt(int64(a))
	difference.Sub(difference, big.NewInt(int64(b)))
	return difference.Mul(difference, difference)
}
