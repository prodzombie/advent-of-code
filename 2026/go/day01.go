package main

import (
	"fmt"
	"math/big"
	"sort"

	"aoc2026/aoc"
)

func solveDay01(input string) (string, string, error) {
	type entry struct {
		value *big.Int
		count int
	}
	counts := make(map[string]*entry)
	for _, line := range aoc.ReadLines(input) {
		value, err := aoc.ParseNatural(line)
		if err != nil {
			return "", "", err
		}
		key := value.String()
		if counts[key] == nil {
			counts[key] = &entry{value: value}
		}
		counts[key].count++
	}
	if len(counts) < 3 {
		return "", "", fmt.Errorf("expected at least three distinct values")
	}

	entries := make([]*entry, 0, len(counts))
	for _, item := range counts {
		entries = append(entries, item)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].value.Cmp(entries[j].value) < 0
	})
	product := func(moreFrequent bool) string {
		sort.SliceStable(entries, func(i, j int) bool {
			if moreFrequent {
				return entries[i].count > entries[j].count
			}
			return entries[i].count < entries[j].count
		})
		result := big.NewInt(1)
		for _, item := range entries[:3] {
			result.Mul(result, item.value)
		}
		return result.String()
	}
	return product(true), product(false), nil
}
