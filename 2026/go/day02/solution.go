package day02

import (
	"fmt"
	"strconv"
	"strings"
)

func Solve(input string) (string, string, error) {
	track := []rune("roygbv")
	program := []rune(strings.Trim(input, " \t\r\n"))
	part1, err := programDistance(track, 0, program)
	if err != nil {
		return "", "", err
	}
	rearranged, err := rearrangeProgram(track, 0, program)
	if err != nil {
		return "", "", err
	}
	part2, err := programDistance(track, 0, rearranged)
	if err != nil {
		return "", "", err
	}
	return strconv.Itoa(part1), strconv.Itoa(part2), nil
}

func programDistance(track []rune, start int, program []rune) (int, error) {
	if start < 0 || start >= len(track) {
		return 0, fmt.Errorf("starting index is outside the track")
	}
	position, total := start, 0
	for _, instruction := range program {
		distance, err := distanceTo(track, position, instruction)
		if err != nil {
			return 0, err
		}
		total += distance
		position = (position + distance) % len(track)
	}
	return total, nil
}

func rearrangeProgram(track []rune, start int, program []rune) ([]rune, error) {
	if start < 0 || start >= len(track) {
		return nil, fmt.Errorf("starting index is outside the track")
	}
	remaining := make(map[rune]int)
	for _, instruction := range program {
		remaining[instruction]++
	}

	rearranged := make([]rune, 0, len(program))
	position := start
	for range program {
		var chosen rune
		farthest := 0
		for instruction := range remaining {
			distance, err := distanceTo(track, position, instruction)
			if err != nil {
				return nil, err
			}
			if distance > farthest {
				chosen, farthest = instruction, distance
			}
		}
		rearranged = append(rearranged, chosen)
		remaining[chosen]--
		if remaining[chosen] == 0 {
			delete(remaining, chosen)
		}
		position = (position + farthest) % len(track)
	}
	return rearranged, nil
}

func distanceTo(track []rune, position int, instruction rune) (int, error) {
	for distance := 1; distance <= len(track); distance++ {
		if track[(position+distance)%len(track)] == instruction {
			return distance, nil
		}
	}
	return 0, fmt.Errorf("no waypoint for instruction %q", instruction)
}
