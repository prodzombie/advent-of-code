package day07

import (
	"errors"
	"fmt"
)

type pointReply struct {
	point locationPoint
	found bool
	err   error
}

type pointRequest struct {
	requester string
	name      string
	reply     chan<- pointReply
}

type calculatedPoint struct {
	name  string
	point locationPoint
	err   error
}

func seedFrontier(index clueIndex) (map[string]locationPoint, []string, error) {
	seen := make(map[string]locationPoint)
	var frontier []string
	for name, clues := range index {
		for _, clue := range clues {
			if len(clue.definitions) != 1 {
				continue
			}
			point, err := clue.definitions[0].locate(nil)
			if err != nil {
				return nil, nil, err
			}
			seen[name] = point
			frontier = append(frontier, name)
			break
		}
	}
	return seen, frontier, nil
}

func expandFrontier(name string, index clueIndex, seen map[string]locationPoint) ([]string, error) {
	unknown := errors.New("point not yet known")
	lookup := func(reference string) (locationPoint, error) {
		point, ok := seen[reference]
		if !ok {
			return locationPoint{}, unknown
		}
		return point, nil
	}

	var added []string
	for _, clue := range index[name] {
		for _, def := range clue.definitions {
			if _, known := seen[def.name]; known {
				continue
			}
			point, err := def.locate(lookup)
			if errors.Is(err, unknown) {
				continue
			}
			if err != nil {
				return added, err
			}
			seen[def.name] = point
			added = append(added, def.name)
		}
	}
	return added, nil
}

func closesWaitCycle(waiters map[string][]pointRequest, requester, target string) bool {
	visited := make(map[string]bool)
	var reachesTarget func(string) bool
	reachesTarget = func(name string) bool {
		if name == "" || visited[name] {
			return false
		}
		if name == target {
			return true
		}
		visited[name] = true
		for _, pending := range waiters[name] {
			if reachesTarget(pending.requester) {
				return true
			}
		}
		return false
	}
	return reachesTarget(requester)
}

func serveKnownPoints(seen map[string]locationPoint, requests <-chan pointRequest, calculated <-chan calculatedPoint) {
	waiters := make(map[string][]pointRequest)
	for {
		select {
		case request, ok := <-requests:
			if !ok {
				return
			}
			point, found := seen[request.name]
			if !found {
				if waiting, inProgress := waiters[request.name]; inProgress {
					if closesWaitCycle(waiters, request.requester, request.name) {
						request.reply <- pointReply{err: fmt.Errorf("lookup of %s by %s would close a wait cycle", request.name, request.requester)}
						continue
					}
					waiters[request.name] = append(waiting, request)
					continue
				}
				waiters[request.name] = []pointRequest{request}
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
			if waiting := waiters[result.name]; len(waiting) > 1 {
				for _, request := range waiting[1:] {
					request.reply <- pointReply{point: result.point, found: found, err: result.err}
				}
			}
			delete(waiters, result.name)
		}
	}
}

func cachedLookup(requests chan<- pointRequest, calculated chan<- calculatedPoint, calculate func(string, lookupPoint) (locationPoint, error)) lookupPoint {
	var lookup func(string, string) (locationPoint, error)
	lookup = func(requester, name string) (locationPoint, error) {
		reply := make(chan pointReply)
		requests <- pointRequest{requester: requester, name: name, reply: reply}
		result := <-reply
		if result.found || result.err != nil {
			return result.point, result.err
		}

		point, err := calculate(name, func(reference string) (locationPoint, error) {
			return lookup(name, reference)
		})
		calculated <- calculatedPoint{name: name, point: point, err: err}
		return point, err
	}
	return func(name string) (locationPoint, error) {
		return lookup("", name)
	}
}

func resolveFrontier(index clueIndex) (map[string]locationPoint, error) {
	seen, frontier, err := seedFrontier(index)
	if err != nil {
		return nil, err
	}
	for head := 0; head < len(frontier); head++ {
		_, haveShovel := seen["SHOVEL"]
		_, haveX := seen["X"]
		if haveShovel && haveX {
			break
		}
		added, err := expandFrontier(frontier[head], index, seen)
		if err != nil {
			return seen, err
		}
		frontier = append(frontier, added...)
	}
	return seen, nil
}

func Solve(input string) (string, string, error) {
	index, err := parseInput(input)
	if err != nil {
		return "", "", err
	}
	seen, err := resolveFrontier(index)
	if err != nil {
		return "", "", err
	}
	shovel, ok := seen["SHOVEL"]
	if !ok {
		return "", "", fmt.Errorf("frontier exhausted before finding SHOVEL")
	}
	partOne := shovel.String()
	x, ok := seen["X"]
	if !ok {
		return partOne, "", fmt.Errorf("frontier exhausted before finding X")
	}
	return partOne, x.String(), nil
}
