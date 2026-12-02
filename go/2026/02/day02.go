package main

import (
	"fmt"
	"os"
	"time"
)

const n = 6 
var idx [256]int8
var dist [n][n]int
var reverseOrder = [n]int{0, 5, 4, 3, 2, 1}

func init() {
	for i := range idx {
		idx[i] = -1
	}
	for i, c := range []byte("roygbv") {
		idx[c] = int8(i)
	}
	for a := 0; a < n; a++ {
		for b := 0; b < n; b++ {
			if b > a {
				dist[a][b] = b - a
			} else {
				dist[a][b] = n + b - a
			}
		}
	}
}

func solve(input []byte) (int, int) {
	var counts [n]int
	part1, prev := 0, 0

	for _, c := range input {
		p := idx[c]
		if p < 0 {
			continue
		}
		part1 += dist[prev][p]
		prev = int(p)
		counts[p]++
	}

	part2, pos := 0, 0
	for _, p := range reverseOrder {
		if counts[p] > 0 {
			part2 += dist[pos][p] + (counts[p]-1)*n
			pos = p
		}
	}
	return part1, part2
}

func main() {
	input, _ := os.ReadFile("input.txt")
	fmt.Println("--2026 day 02 solution--")
	start := time.Now()
	p1, p2 := solve(input)
	elapsed := time.Since(start)

	fmt.Println(p1)
	fmt.Println(p2)
	fmt.Println(elapsed)
}