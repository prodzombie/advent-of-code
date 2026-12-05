package day05

import (
	"strconv"

	"aoc2026/aoc/graph"
)

func Solve(input string) (string, string, error) {
	buttons, err := parseButtons(input)
	if err != nil {
		return "", "", err
	}

	partOne, err := sumDisplays(buttons, 3)
	if err != nil {
		return "", "", err
	}

	for i, press := range buttons {
		buttons[i] = fourDigitButton(press)
	}
	partTwo, err := sumDisplays(buttons, 0)
	if err != nil {
		return "", "", err
	}
	return strconv.Itoa(partOne), strconv.Itoa(partTwo), nil
}

// sumDisplays adds each newly discovered display value once.
// A maxPresses of zero searches until no more values are reachable.
func sumDisplays(buttons []button, maxPresses int) (int, error) {
	neighbors := func(display int) ([]int, error) {
		results := make([]int, 0, len(buttons))
		for _, press := range buttons {
			result, err := press(display)
			if err != nil {
				return nil, err
			}
			results = append(results, result)
		}
		return results, nil
	}

	search := graph.NewBFS(0)
	sum := 0
	for presses := 0; maxPresses == 0 || presses < maxPresses; presses++ {
		layer, err := search.Advance(neighbors)
		if err != nil {
			return 0, err
		}
		if len(layer) == 0 {
			break
		}
		for _, display := range layer {
			sum += display
		}
	}
	return sum, nil
}

func fourDigitButton(press button) button {
	return func(display int) (int, error) {
		result, err := press(display)
		if result > 9999 {
			return display, err
		}
		return result, err
	}
}
