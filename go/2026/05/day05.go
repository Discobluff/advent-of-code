package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func toInt(str string) int {
	n, _ := strconv.Atoi(str)
	return n
}

func applyButton(v int, button string) int {
	b := strings.Trim(button, "[]")
	str := strconv.Itoa(v)
	switch {
	case b == "bksp":
		return v / 10
	case b == "oct":
		return toInt(strconv.FormatInt(int64(v), 8))
	case strings.HasPrefix(b, "*"):
		return v * toInt(b[1:])
	case strings.HasPrefix(b, "/"):
		return v / toInt(b[1:])
	case strings.Contains(b, "->"):
		parts := strings.Split(b, "->")
		return toInt(strings.ReplaceAll(str, parts[0], parts[1]))
	default:
		if v == 0 {
			return toInt(b)
		}
		return toInt(str + b)
	}
}

func part1(buttons []string) int {
	reached := map[int]struct{}{0: {}}
	todo := map[int]struct{}{0: {}}

	for range 3 {
		next := map[int]struct{}{}
		for v := range todo {
			for _, b := range buttons {
				next[applyButton(v, b)] = struct{}{}
			}
		}
		for v := range next {
			reached[v] = struct{}{}
		}
		todo = map[int]struct{}{}
	}

	sum := 0
	for v := range reached {
		sum += v
	}
	return sum
}

func part2(buttons []string) int {
	reached := make([]bool, 10000)
	todo := map[int]bool{0: true}

	for len(todo) != 0{
		next := map[int]bool{}
		for v := range todo {
			for _, b := range buttons {
				nextValue := applyButton(v, b)
				if nextValue <= 9999 {
					ok1 := reached[nextValue]
					_, ok2 := todo[nextValue]
					if !ok1 && !ok2 {
						next[nextValue] = true
					}
				}
			}
		}
		for v := range next {
			reached[v] = true
		}
		todo = next
	}

	sum := 0
	for _,v := range reached {
		if v {
			sum += 1
		}
	}
	return sum
}

func main() {
	input, _ := os.ReadFile("input.txt")
	buttons := strings.Fields(string(input))

	start := time.Now()
	fmt.Println(part1(buttons))
	fmt.Println(part2(buttons))
	fmt.Println(time.Since(start))
}