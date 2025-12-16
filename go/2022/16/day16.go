package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"time"

	. "github.com/Discobluff/advent-of-code/go/utils/set"
)

//go:embed test.txt
var input string

type Valve struct {
	open bool
	rate int
	lead Set[string]
}

func parse(lines []string) map[string]Valve {
	var res map[string]Valve = make(map[string]Valve)
	for _, line := range lines {
		var key string
		var value Valve
		value.lead = make(Set[string])
		fmt.Sscanf(line, "Valve %s has flow rate=%d;%s", &key, &value.rate)
		var connections = strings.Split(line, "valve")[1]
		if connections[0] == 's' {
			connections = connections[2:]
		} else {
			connections = connections[1:]
		}
		for _, valve := range strings.Split(connections, ", ") {
			Add(value.lead, valve)
		}
		res[key] = value
	}
	return res
}

func copyMap(m map[string]Valve) map[string]Valve {
	var res map[string]Valve = make(map[string]Valve)
	for key, value := range m {
		res[key] = value
	}
	return res
}

func solveBruteForce(valves map[string]Valve, currentValve string, minutes int, score int, maxMinutes int) int {
	fmt.Println(currentValve, minutes)
	if minutes == maxMinutes {
		return score
	}
	var candidates []int
	if !valves[currentValve].open {
		var nextMap = copyMap(valves)
		var nextValve = nextMap[currentValve]
		nextValve.open = true
		nextMap[currentValve] = nextValve
		candidates = append(candidates, solveBruteForce(nextMap, currentValve, minutes+1, score+nextValve.rate*(maxMinutes-minutes-1), maxMinutes))
	}
	for nextValve := range valves[currentValve].lead {
		candidates = append(candidates, solveBruteForce(valves, nextValve, minutes+1, score, maxMinutes))
	}
	return slices.Max(candidates)
}

func part1(input string) int {
	var lines = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	var valves = parse(lines)
	// fmt.Println(valves)
	// return 0
	return solveBruteForce(valves, "AA", 0, 0, 30)
}

// func part2(input string) int {
// 	var lines = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
// 	var res int
// 	return res
// }

func main() {
	fmt.Println("--2024 day 05 solution--")
	start := time.Now()
	fmt.Println("part1 : ", part1(input))
	fmt.Println(time.Since(start))
	// start = time.Now()
	// fmt.Println("part2 : ", part2(input))
	// fmt.Println(time.Since(start))
}
