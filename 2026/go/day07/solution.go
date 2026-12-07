package day07

import "fmt"

func Solve(input string) (string, string, error) {
	rows, err := parseEquations(input)
	if err != nil {
		return "", "", err
	}
	seen := solveEquations(rows)
	shovel, ok := seen["SHOVEL"]
	if !ok {
		return "", "", fmt.Errorf("equations do not determine SHOVEL")
	}
	partOne := shovel.String()
	x, ok := seen["X"]
	if !ok {
		return partOne, "", fmt.Errorf("equations do not determine X")
	}
	return partOne, x.String(), nil
}
