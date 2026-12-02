package main

import (
	_ "embed"
	"fmt"
	"strings"
	"time"
)


//go:embed input.txt
var input string

const pattern = "roygbv"
const reversePattern = "rvbgyo"

func part1(line string) int {
	start := 0
	distance := 0
	for _,next := range line {
		for i,v := range pattern {
			if next == v {
				if i > start {
					distance += i - start
				} else {
					distance += len(pattern) + i - start
				}
				start = i

			}
		}
	}
	return distance
}

func part2(line string) int {
	occ := make(map[rune]int)
	for _,val := range line {
		occ[val]++
	}
	index := 0
	newPattern := make([]rune, len(line))
	for _,val := range reversePattern {
		occu, ok := occ[val]
		if ok {
			for range occu {
				newPattern[index] = val
				index++
			}
		}
	}
	return part1(string(newPattern))
}

func main() {
	start:= time.Now()
	line := strings.TrimSuffix(input, "\n")
	fmt.Println(part1(line))
	fmt.Println(part2(line))
	fmt.Println(time.Since(start))
}
