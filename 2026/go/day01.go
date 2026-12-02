package main

import (
	"fmt"
	"math/big"
	"sort"
	"strings"
)

func solveDay01(input string) (string, string, error) {
	type entry struct {
		value *big.Int
		count int
	}
	counts := make(map[string]*entry)
	for _, line := range strings.Split(input, "\n") {
		line = strings.Trim(line, " \t\r\n")
		if line == "" {
			continue
		}
		if strings.Trim(line, "0123456789") != "" {
			return "", "", fmt.Errorf("expected unsigned decimal: %q", line)
		}
		key := strings.TrimLeft(line, "0")
		if key == "" {
			key = "0"
		}
		if counts[key] == nil {
			value, _ := new(big.Int).SetString(key, 10)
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
