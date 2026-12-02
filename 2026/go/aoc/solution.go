package aoc

import "time"

type Solver[T any] func(input string) (T, error)

type DaySolution[T any] struct {
	Part1, Part2 Solver[T]
}

// Solve gives both solvers the same input and returns the first error.
func (s DaySolution[T]) Solve(input string) (part1, part2 T, err error) {
	part1, err = s.Part1(input)
	if err != nil {
		return
	}
	part2, err = s.Part2(input)
	return
}

type Metrics[T any] struct {
	Part1Result, Part2Result T
	Part1Time, Part2Time     time.Duration
}

func (m Metrics[T]) TotalTime() time.Duration {
	return m.Part1Time + m.Part2Time
}

// Measure times each part separately and returns the first error.
func (s DaySolution[T]) Measure(input string) (Metrics[T], error) {
	start := time.Now()
	part1, err := s.Part1(input)
	elapsed1 := time.Since(start)
	if err != nil {
		return Metrics[T]{}, err
	}

	start = time.Now()
	part2, err := s.Part2(input)
	elapsed2 := time.Since(start)
	if err != nil {
		return Metrics[T]{}, err
	}
	return Metrics[T]{
		Part1Result: part1, Part2Result: part2,
		Part1Time: elapsed1, Part2Time: elapsed2,
	}, nil
}
