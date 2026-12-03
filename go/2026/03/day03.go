package main

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
	"time"
)

type position struct {
	line int
	column int
}

func part1(lines []string) int {
	count := 0
	n := len(lines)
	m := len(lines[0])
	for l1 := range n {
		for c1 := range m {
			if lines[l1][c1] == '#' {
					for square := 1 ; square + l1 < n && square + c1 < m ; square++ {
						l2 := l1+square
						c2 := c1+square
						if lines[l2][c2] == '#' && lines[l1][c2] == '#' && lines[l2][c1] == '#' {
							count++
						}
					}
			}
		}
	}
	return count
}

func part2(lines []string) int {
    count := 0
    n := len(lines)
    m := len(lines[0])
    for l1 := range n {
        for c1 := range m {
            if lines[l1][c1] == '#' {
				for dl := 0; l1+dl < n; dl++ {
					for dc := 1; c1+dc < m; dc++ {
						l2, c2 := l1+dl, c1+dc
						l3, c3 := l1+dl+dc, c1+dc-dl
						l4, c4 := l1+dc, c1-dl
	
						if c3 < 0 || c3 >= m || l3 >= n {
							continue
						}
						if c4 < 0 || c4 >= m || l4 >= n {
							continue
						}
						if lines[l2][c2] == '#' && lines[l3][c3] == '#' && lines[l4][c4] == '#' {
							count++
						}
					}
				}
            }
        }
    }
    return count
}

func main() {
	input, _ := os.ReadFile("input.txt")
	lines := strings.Split(string(input), "\n")
	start:= time.Now()
	fmt.Println(part1(lines))
	fmt.Println(part2(lines))
	fmt.Println(time.Since(start))
}
