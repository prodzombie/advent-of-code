package day07

import (
	"fmt"

	"aoc2026/aoc/geometry"
)

type pointReply struct {
	point geometry.Point2
	found bool
	err   error
}

type pointRequest struct {
	name  string
	reply chan<- pointReply
}

type calculatedPoint struct {
	name  string
	point geometry.Point2
	err   error
}

func serveKnownPoints(seen map[string]geometry.Point2, requests <-chan pointRequest, calculated <-chan calculatedPoint) {
	// A name is present from its first cache miss until its result arrives.
	waiters := make(map[string][]chan<- pointReply)
	for {
		select {
		case request, ok := <-requests:
			if !ok {
				return
			}
			point, found := seen[request.name]
			if !found {
				if waiting, inProgress := waiters[request.name]; inProgress {
					waiters[request.name] = append(waiting, request.reply)
					continue
				}
				waiters[request.name] = nil
			}
			request.reply <- pointReply{point: point, found: found}
		case result, ok := <-calculated:
			if !ok {
				calculated = nil
				continue
			}
			found := result.err == nil
			if found {
				seen[result.name] = result.point
			}
			for _, reply := range waiters[result.name] {
				reply <- pointReply{point: result.point, found: found, err: result.err}
			}
			delete(waiters, result.name)
		}
	}
}

func cachedLookup(requests chan<- pointRequest, calculated chan<- calculatedPoint, calculate lookupPoint) lookupPoint {
	return func(name string) (geometry.Point2, error) {
		reply := make(chan pointReply)
		requests <- pointRequest{name: name, reply: reply}
		result := <-reply
		if result.found || result.err != nil {
			return result.point, result.err
		}

		point, err := calculate(name)
		calculated <- calculatedPoint{name: name, point: point, err: err}
		return point, err
	}
}

func Solve(input string) (string, string, error) {
	definitions, err := parseInput(input)
	if err != nil {
		return "", "", err
	}
	requests := make(chan pointRequest)
	calculated := make(chan calculatedPoint)
	go serveKnownPoints(make(map[string]geometry.Point2), requests, calculated)
	defer close(requests)

	var lookup lookupPoint
	lookup = cachedLookup(requests, calculated, func(name string) (geometry.Point2, error) {
		candidates := definitions[name]
		if len(candidates) != 1 {
			return geometry.Point2{}, fmt.Errorf("location %q has %d definitions, expected one", name, len(candidates))
		}
		return candidates[0](lookup)
	})
	shovel, err := lookup("SHOVEL")
	if err != nil {
		return "", "", err
	}
	return fmt.Sprintf("%d,%d", shovel.X, shovel.Y), "", nil
}
