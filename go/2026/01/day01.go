package main

import (
	_ "embed"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type pair struct {
    num   int
    count int
}

func buildOccurencies(numbers []string) []pair {
	res := make([]pair, 0, len(numbers))
	presents := make(map[int]struct{})
	for _,number := range numbers {
		value, _ := strconv.Atoi(number)
		_, present := presents[value]
		if !present {
			presents[value] = struct{}{}
			res = append(res, pair{value, 1})
		} else {
			for i,p := range res {
				if p.num == value {
					res[i] = pair{p.num, p.count + 1}
				}
				ind := i
				for ind>0 && res[ind].count > res[ind-1].count {
					res[ind], res[ind-1] = res[ind-1], res[ind]
					ind--
				}
			}
		}
	}
	return res
}

func part1(lines []string) int {
	occurencies := buildOccurencies(lines)
	return occurencies[0].num * occurencies[1].num * occurencies[2].num
}

func part2(lines []string) int {
	occurencies := buildOccurencies(lines)
	n := len(occurencies)
	return occurencies[n-1].num * occurencies[n-2].num * occurencies[n-3].num
}

func main() {
	input, _ := os.ReadFile("input.txt")
	fmt.Println("--2026 day 01 solution--")
	start := time.Now()
	fmt.Println("part1 : ", part1(strings.Split(strings.TrimSuffix(string(input), "\n"), "\n")))
	fmt.Println(time.Since(start))
	start = time.Now()
	fmt.Println("part2 : ", part2(strings.Split(strings.TrimSuffix(string(input), "\n"), "\n")))
	fmt.Println(time.Since(start))
}
