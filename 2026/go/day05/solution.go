package day05

import "strconv"

func Solve(input string) (string, string, error) {
	buttons, err := parseButtons(input)
	if err != nil {
		return "", "", err
	}

	partOne := newSearch()
	for press := 0; press < 3; press++ {
		if err := partOne.advance(buttons); err != nil {
			return "", "", err
		}
	}

	for i, press := range buttons {
		buttons[i] = fourDigitButton(press)
	}
	partTwo := newSearch()
	for len(partTwo.frontier) > 0 {
		if err := partTwo.advance(buttons); err != nil {
			return "", "", err
		}
	}
	return strconv.Itoa(partOne.sum), strconv.Itoa(partTwo.sum), nil
}

type search struct {
	seen     map[int]bool
	frontier []int
	sum      int
}

func newSearch() search {
	return search{seen: map[int]bool{0: true}, frontier: []int{0}}
}

func (s *search) advance(buttons []button) error {
	var next []int
	for _, number := range s.frontier {
		for _, press := range buttons {
			result, err := press(number)
			if err != nil {
				return err
			}
			if s.seen[result] {
				continue
			}
			s.seen[result] = true
			s.sum += result
			next = append(next, result)
		}
	}
	s.frontier = next
	return nil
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
