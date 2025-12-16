package main

import (
	_ "embed"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	. "github.com/Discobluff/advent-of-code/go/utils/positions"
)

var line = []Position{{Line: 0, Column: 0}, {Line: 0, Column: 1}, {Line: 0, Column: 2}, {Line: 0, Column: 3}}
var cross = []Position{{Line: 0, Column: 1}, {Line: 1, Column: 0}, {Line: 1, Column: 1}, {Line: 1, Column: 2}, {Line: 2, Column: 1}}
var l = []Position{{Line: 0, Column: 0}, {Line: 0, Column: 1}, {Line: 0, Column: 2}, {Line: 1, Column: 2}, {Line: 2, Column: 2}}
var rod = []Position{{Line: 0, Column: 0}, {Line: 1, Column: 0}, {Line: 2, Column: 0}, {Line: 3, Column: 0}}
var square = []Position{{Line: 0, Column: 0}, {Line: 0, Column: 1}, {Line: 1, Column: 0}, {Line: 1, Column: 1}}
var pieces = [][]Position{line, cross, l, rod, square}

func addSlicePositions(pos []Position, direction Position) []Position {
	var res []Position = make([]Position, len(pos))
	for i, p := range pos {
		res[i] = AddPositions(p, direction)
	}
	return res
}

func getCoords(piece []Position) (int, int, int, int) {
	var minLine, maxLine, minColumn, maxColumn = -1, -1, -1, -1
	for _, p := range piece {
		if minLine == -1 || p.Line < minLine {
			minLine = p.Line
		}
		if maxLine == -1 || p.Line > maxLine {
			maxLine = p.Line
		}
		if minColumn == -1 || p.Column < minColumn {
			minColumn = p.Column
		}
		if maxColumn == -1 || p.Column > maxColumn {
			maxColumn = p.Column
		}
	}
	return minLine, maxLine, minColumn, maxColumn
}

func getTop(grid [][]bool) int {
	for i := len(grid) - 1; i >= 0; i-- {
		if slices.Contains(grid[i], true) {
			return i
		}
	}
	return -1
}

func move(grid [][]bool, piece []Position, direction Position) ([]Position, bool) {
	var minColumn = 0
	var maxColumn = len(grid[0]) - 1
	var nextPiece = addSlicePositions(piece, direction)
	// var minL, maxL, minC, maxC = getCoords(nextPiece)
	for _, pos := range nextPiece {
		if pos.Column < minColumn {
			return piece, false
		}
		if pos.Column > maxColumn {
			return piece, false
		}
	}
	for _, pos := range nextPiece {
		if pos.Line < 0 {
			return piece, true
		}
		if grid[pos.Line][pos.Column] {
			return piece, true
		}
	}
	return nextPiece, false
}

func affLine(line []bool) {
	for _, c := range line {
		if c {
			fmt.Printf("#")
		} else {
			fmt.Printf(".")
		}

	}
	fmt.Printf("\n")
}

func affGrid(grid [][]bool) {
	slices.Reverse(grid)
	for _, l := range grid {
		affLine(l)
	}
	slices.Reverse(grid)
}

func solve(input string, count int, wide int) int {
	var index int
	var indexMoves int
	var grid [][]bool
	var currentPiece = pieces[index%len(pieces)]
	currentPiece = addSlicePositions(currentPiece, Position{Line: 0, Column: 2})
	currentPiece = addSlicePositions(currentPiece, Position{Line: getTop(grid) + 4, Column: 0})
	for _, p := range currentPiece {
		for p.Line >= len(grid) {
			grid = append(grid, make([]bool, wide))
		}
	}
	var ok bool
	for index < count {
		// fmt.Println(index, indexMoves)
		// fmt.Println(currentPiece)
		affGrid(grid)
		fmt.Println("-------------------------")
		currentPiece, _ = move(grid, currentPiece, Directions[input[indexMoves%len(input)]])
		indexMoves++
		if indexMoves == len(input) {
			fmt.Println(index)
		}
		currentPiece, ok = move(grid, currentPiece, Position{Line: -1, Column: 0})
		if ok {
			for _, p := range currentPiece {
				grid[p.Line][p.Column] = true
			}
			index++
			currentPiece = pieces[index%len(pieces)]
			currentPiece = addSlicePositions(currentPiece, Position{Line: 0, Column: 2})
			currentPiece = addSlicePositions(currentPiece, Position{Line: getTop(grid) + 4, Column: 0})
			for _, p := range currentPiece {
				for p.Line >= len(grid) {
					grid = append(grid, make([]bool, wide))
				}
			}
		}

	}
	// fmt.Println(indexMoves, len(input))
	// fmt.Println("-----------")
	// affGrid(grid)
	return getTop(grid) + 1
}

func part1(input string) int {
	return solve(input, 60, 7)
}

func part2(input string) int {
	var lines = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	return len(lines)
}

func main() {
	input, _ := os.ReadFile("input.txt")
	fmt.Println("--2022 day 17 solution--")
	start := time.Now()
	fmt.Println("part1 : ", part1(string(input)))
	fmt.Println(time.Since(start))
	start = time.Now()
	fmt.Println("part2 : ", part2(string(input)))
	fmt.Println(time.Since(start))
}
