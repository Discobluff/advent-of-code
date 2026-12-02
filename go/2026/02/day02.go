package main

import (
	_ "embed"
	"fmt"
	"os"
	"time"
)

type result struct {
	part1 int
	part2 int
}

const pattern = "roygbv"
const reversePattern = "rvbgyo"
var positions = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

func calculateDistance(start int, end int, len int) int {
	if end > start {
		return end - start
	}
	return len + end - start
}

func part1(line string) int {
	start := 0
	distance := 0
	for _,next := range line {
		newPosition, ok := positions[next]
		if ok {
			distance += calculateDistance(start, newPosition, len(pattern))
			start = newPosition
		}
	}
	return distance
}

func part2(line string) int {
	occ := make(map[rune]int)
	for _,val := range line {
		occ[val]++
	}
	position := 0
	res := 0
	for _,val := range reversePattern {
		occu, ok := occ[val]
		if ok {
			res += calculateDistance(position, positions[val], len(pattern))
			position = positions[val]
			if occu > 1 {
				res += (occu-1) * calculateDistance(position, positions[val], len(pattern))
			}
		}
	}
	return res
}

func main() {
	input, _ := os.ReadFile("input.txt")
	start:= time.Now()
	fmt.Println(part1(string(input)))
	fmt.Println(part2(string(input)))
	fmt.Println(time.Since(start))
}
