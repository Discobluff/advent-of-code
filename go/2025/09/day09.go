package main

import (
	_ "embed"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"github.com/Discobluff/advent-of-code/go/utils/positions"
)

func getArea(pos1, pos2 positions.Position)int{
	return int((1. + math.Abs(float64(pos1.Line-pos2.Line))) * (1. + math.Abs(float64(pos1.Column-pos2.Column))))
}

func parse(input string)[]positions.Position{
	var lines []string = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	var res []positions.Position = make([]positions.Position, len(lines))
	for i,line := range lines{
		fmt.Sscanf(line, "%d,%d", &res[i].Column, &res[i].Line)
	}
	return res
}

func intersect(polygon []positions.Position, minLine, maxLine, minColumn, maxColumn int) bool {
	for i := range polygon {
		var p1 = polygon[i]
		var p2 = polygon[(i+1)%len(polygon)]

		if p1.Column == p2.Column {
			var vx = p1.Column
			var vyMin = min(p1.Line, p2.Line)
			var vyMax = max(p1.Line, p2.Line)

			if minColumn < vx && vx < maxColumn {
				var overlapMin = max(vyMin, minLine)
				var overlapMax = min(vyMax, maxLine)
				if overlapMin < overlapMax {
					return true
				}
			}
		} else if p1.Line == p2.Line {
			var hy = p1.Line
			var hxMin = min(p1.Column, p2.Column)
			var hxMax = max(p1.Column, p2.Column)
			if minLine < hy && hy < maxLine {
				var overlapMin = max(hxMin, minColumn)
				var overlapMax = min(hxMax, maxColumn)
				if overlapMin < overlapMax {
					return true
				}
			}
		}
	}

	return false
}

func isValid(polygon []positions.Position, pos1, pos2 positions.Position)bool{
	var minLine = min(pos1.Line, pos2.Line)
	var maxLine = max(pos1.Line, pos2.Line)
	var minColumn = min(pos1.Column, pos2.Column)
	var maxColumn = max(pos1.Column, pos2.Column)
	return !intersect(polygon, minLine, maxLine, minColumn, maxColumn)
}


func solve(input string, part2 bool) int {
	var positionsList []positions.Position =  parse(input)
	var maxArea int
	for _,pos1 := range positionsList{
		for _,pos2 := range positionsList{
			var area int = getArea(pos1, pos2)
			if area > maxArea{
				if !part2 || (part2 && isValid(positionsList, pos1, pos2)){
					maxArea = area
				}
			}
		}
	}
	return maxArea
}

func part1(input string) int {
	return solve(input, false)
}

func part2(input string) int {
	return solve(input, true)
}

func main() {
	input, _ := os.ReadFile("input.txt")
	fmt.Println("--2025 day 09 solution--")
	start := time.Now()
	fmt.Println("part1 : ", part1(string(input)))
	fmt.Println(time.Since(start))
	start = time.Now()
	fmt.Println("part2 : ", part2(string(input)))
	fmt.Println(time.Since(start))
}
