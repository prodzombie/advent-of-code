package day03

import (
	"strconv"
	"sync"

	"aoc2026/aoc/geometry"
	"aoc2026/aoc/grid"
)

func Solve(input string) (string, string, error) {
	board := grid.Parse(input)
	width, height := board.Dimensions()
	isMarked := func(point geometry.Point2) bool {
		cell, ok := board.CellAt(point)
		return ok && cell == '#'
	}

	var marked []geometry.Point2
	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			point := geometry.Point2{X: x, Y: y}
			if isMarked(point) {
				marked = append(marked, point)
			}
		}
	}

	type subtotal struct{ part1, part2 int }
	const workerCount = 4
	jobs := make(chan int)
	results := make(chan subtotal)
	var workers sync.WaitGroup
	workers.Add(workerCount)
	for i := 0; i < workerCount; i++ {
		go func() {
			defer workers.Done()
			local := subtotal{}
			for endpoint := range jobs {
				point := marked[endpoint]
				for _, start := range marked[:endpoint] {
					edge := geometry.Direction{DX: point.X - start.X, DY: point.Y - start.Y}
					// Use the edge ending at the last corner in column-first order.
					if edge.DY <= 0 {
						continue
					}
					offset := edge.Rotate(1)
					if isMarked(point.Step(offset)) && isMarked(start.Step(offset)) {
						local.part2++
						if edge.DX == 0 {
							local.part1++
						}
					}
				}
			}
			results <- local
		}()
	}
	go func() {
		for endpoint := range marked {
			jobs <- endpoint
		}
		close(jobs)
		workers.Wait()
		close(results)
	}()

	part1, part2 := 0, 0
	for result := range results {
		part1 += result.part1
		part2 += result.part2
	}
	return strconv.Itoa(part1), strconv.Itoa(part2), nil
}
