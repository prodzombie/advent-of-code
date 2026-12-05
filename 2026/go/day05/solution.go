package day05

import "strconv"

func Solve(input string) (string, string, error) {
	buttons, err := parseButtons(input)
	if err != nil {
		return "", "", err
	}

	seen := map[int]bool{0: true}
	frontier := []int{0}
	sum := 0
	for press := 0; press < 3; press++ {
		var next []int
		for _, number := range frontier {
			for _, pressButton := range buttons {
				result, err := pressButton(number)
				if err != nil {
					return "", "", err
				}
				if seen[result] {
					continue
				}
				seen[result] = true
				sum += result
				next = append(next, result)
			}
		}
		frontier = next
	}
	return strconv.Itoa(sum), "", nil
}
