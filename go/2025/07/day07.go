package main

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
	"time"
	"github.com/Discobluff/advent-of-code/go/utils/positions"
	"github.com/Discobluff/advent-of-code/go/utils/set"
)

func solvePart1(lines []string, pos set.Set[positions.Position])int{

	var newPositions set.Set[positions.Position] = set.DefSet[positions.Position]()
	var res = 0
	for p := range pos{
		if p.Line == len(lines)-1{
			return 0
		}
		position0 := positions.DefPosition(p.Line+1,p.Column)
		if lines[position0.Line][position0.Column] == '.'{
			set.Add(newPositions, position0)
		} else{
			position1 := positions.DefPosition(p.Line+1,p.Column-1)
			position2 := positions.DefPosition(p.Line+1,p.Column+1)
			res++
			set.Add(newPositions, position1)
			set.Add(newPositions, position2)
		}

	}
	return res + solvePart1(lines, newPositions)
}

func solvePart2(lines []string, pos map[positions.Position]int)int{

	var newPositions map[positions.Position]int = make(map[positions.Position]int)
	for p,occ := range pos{
		if p.Line == len(lines)-1{
			var res int
			for _,val := range pos{
				res+=val
			}
			return res
		}
		position0 := positions.DefPosition(p.Line+1,p.Column)
		if lines[position0.Line][position0.Column] == '.'{
			newPositions[position0]+=occ
		} else{
			position1 := positions.DefPosition(p.Line+1,p.Column-1)
			position2 := positions.DefPosition(p.Line+1,p.Column+1)
			newPositions[position1]+=occ
			newPositions[position2]+=occ
		}

	}
	return solvePart2(lines, newPositions)
}

func part1(input string) int {
	var lines = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	var start positions.Position
	for i:= range lines[0]{
		if lines[0][i] == 'S'{
			start = positions.DefPosition(0,i)
			break
		}
	}
	setSplit := set.DefSet[positions.Position]()
	set.Add(setSplit, start)
	var res = solvePart1(lines, setSplit)
	return res
}

func part2(input string) int {
	var lines = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	var start positions.Position
	for i:= range lines[0]{
		if lines[0][i] == 'S'{
			start = positions.DefPosition(0,i)
			break
		}
	}
	var setSplit map[positions.Position]int = make(map[positions.Position]int)
	setSplit[start] = 1
	var res = solvePart2(lines, setSplit)
	return res
}

func main() {
	input, _ := os.ReadFile("input.txt")
	fmt.Println("--2025 day 07 solution--")
	start := time.Now()
	fmt.Println("part1 : ", part1(string(input)))
	fmt.Println(time.Since(start))
	start = time.Now()
	fmt.Println("part2 : ", part2(string(input)))
	fmt.Println(time.Since(start))
}
