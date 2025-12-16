package main

import (
	_ "embed"
	"fmt"
	"strings"
	"time"
)

//go:embed input.txt
var input string

func parseSchematic(schematic []string) []int {
	var res []int = make([]int, len(schematic[0]))
	for _, line := range schematic {
		for column, val := range line {
			if val == '#' {
				res[column]++
			}
		}
	}
	return res
}

func fit(key []int, lock []int) bool {
	for i := range key {
		if key[i]+lock[i] > 5 {
			return false
		}
	}
	return true
}

func part1(input string) int {
	var lines = strings.TrimSuffix(input, "\n")
	var keys [][]int
	var locks [][]int
	for _, schematic := range strings.Split(lines, "\n\n") {
		var split = strings.Split(schematic, "\n")
		if schematic[0] == '#' {
			locks = append(locks, parseSchematic(split[1:]))
		} else {
			keys = append(keys, parseSchematic(split[:len(split)-1]))
		}
	}
	var res int
	for _, key := range keys {
		for _, lock := range locks {
			if fit(key, lock) {
				res++
			}
		}
	}
	return res
}

// func part2(input string) int {
// 	var lines = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
// 	var res int
// 	return res
// }

func main() {
	fmt.Println("--2024 day 25 solution--")
	start := time.Now()
	fmt.Println("part1 : ", part1(input))
	fmt.Println(time.Since(start))
	// start = time.Now()
	// fmt.Println("part2 : ", part2(input))
	// fmt.Println(time.Since(start))
}
