// Package geometry defines integer points and directions for two- and
// three-dimensional coordinates.
package geometry

import "math/big"

type Point2 struct {
	X, Y int
}

type Point3 struct {
	X, Y, Z int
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

type Direction struct {
	DX, DY int
}

// Rotate turns d clockwise by quarterTurns on a grid whose Y axis points down.
func (d Direction) Rotate(quarterTurns int) Direction {
	for turns := (quarterTurns%4 + 4) % 4; turns > 0; turns-- {
		d.DX, d.DY = -d.DY, d.DX
	}
	return d
}

// Step returns p displaced by direction, independent of grid bounds.
func (p Point2) Step(direction Direction) Point2 {
	return Point2{p.X + direction.DX, p.Y + direction.DY}
}
