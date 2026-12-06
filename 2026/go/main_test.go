package main

import (
	"fmt"
	"os"
	"sort"
	"testing"
)

func BenchmarkSolve(b *testing.B) {
	days := make([]int, 0, len(solvers))
	for day := range solvers {
		days = append(days, day)
	}
	sort.Ints(days)

	for _, day := range days {
		b.Run(fmt.Sprintf("day%02d", day), func(b *testing.B) {
			path := inputPath(day)
			data, err := os.ReadFile(path)
			if os.IsNotExist(err) {
				b.Skipf("puzzle input missing at %s", path)
			}
			if err != nil {
				b.Fatal(err)
			}

			input := string(data)
			solve := solvers[day]
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, _, err := solve(input); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
