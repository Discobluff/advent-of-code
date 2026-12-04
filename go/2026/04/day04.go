package main

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
	"time"
)

func solveBarcode(barcode string) int {
	for sizePossible := 1 ; sizePossible <= len(barcode) ; sizePossible++ {
		candidate := make([]rune, sizePossible)
		ok := true
		for index, color := range barcode {
			if color == '?' || candidate[index%sizePossible] == color{
				continue
			}
			if candidate[index%sizePossible] == 0 {
				candidate[index%sizePossible] = color
				continue
			}
			ok = false
			break
		}
		if (ok) {
			return sizePossible
		}
	}
	return len(barcode)
}

func part1(lines []string) int {
	res := 0
	for _, barcode := range lines {
		res += solveBarcode(barcode)
	}
	return res
}

func part2(line string) int {
	return solveBarcode(line)
}

func main() {
	input, _ := os.ReadFile("input.txt")
	lines := strings.Split(string(input), "\n")
	input2 := strings.ReplaceAll(string(input), "\n", "")
	start:= time.Now()
	fmt.Println(part1(lines))
	fmt.Println(part2(input2))
	fmt.Println(time.Since(start))
}
