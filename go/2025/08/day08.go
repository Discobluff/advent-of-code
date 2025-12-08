package main

import (
	_ "embed"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"time"
)
type box struct{
	x,y,z int
}

func parseLine(line string)box{
	var res box
	fmt.Sscanf(line, "%d,%d,%d", &res.x, &res.y, &res.z)
	return res
}

func parseLines(lines []string) []box{
	var res []box = make([]box, len(lines))
	for i,line := range lines{
		res[i] = parseLine(line)
	}
	return res
}

func distance(box1 box, box2 box)float64{
	return math.Pow(float64(box1.x-box2.x),2.) + math.Pow(float64(box1.y-box2.y),2.) + math.Pow(float64(box1.z-box2.z),2.)
}

func findMinDistance(distances [][]float64, treated [][]bool)(int,int){
	var line,column int
	var valueMin float64 = math.Inf(1)
	for i,distanceLine := range distances{
		for j, valueDistance := range distanceLine{
			if !treated[i][j] && valueDistance < valueMin{
				valueMin = valueDistance
				line = i
				column = j
			}
		}
	}
	return line,column
}

func argSort(distances []float64)[]int{
	indices := make([]int, len(distances))
	for i := range distances {
		indices[i] = i
	}
	sort.Slice(indices, func(i, j int) bool {
		return distances[indices[i]] < distances[indices[j]]
	})
	return indices
}

func part1(input string) int {
	var lines = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	var nbPairs = 10
	if len(lines)>100{
		nbPairs = 1000
	}
	var boxes = parseLines(lines)
	var distances [][]float64 = make([][]float64, len(boxes))
	for i,box1 := range boxes{
		distances[i] = make([]float64, len(boxes))
		for j,box2 := range boxes{
			distances[i][j] = distance(box1, box2)
		}
	}
	var treated [][]bool = make([][]bool, len(boxes))
	for i:=range boxes{
		treated[i] = make([]bool, len(boxes))
		treated[i][i] = true
	}

	var network []int = make([]int, len(boxes))
	for i := range boxes{
		network[i] = i
	}
	for range nbPairs{
		var line,column = findMinDistance(distances, treated)
		treated[line][column] = true
		treated[column][line] = true
		var oldValue = network[column]
		for k, valK := range network{
			if valK == oldValue{
				network[k] = network[line]
			}
		}
	}
	var occ map[int]int = map[int]int{}
	for _,val := range network{
		occ[val] += 1
	}
	var greatest [3]int
	for _, occu := range occ {
		if occu > greatest[0] {
			greatest[0], greatest[1], greatest[2] = occu, greatest[0], greatest[1]
		} else if occu > greatest[1] {
			greatest[1], greatest[2] = occu, greatest[1]
		} else if occu > greatest[2] {
			greatest[2] = occu
		}
	}
	return greatest[0]*greatest[1]*greatest[2]
}

func getIndex(i,j,n int)int{
	return i*n+j
}

func getIndexes(k,n int)(int,int){
	return k/n,k%n
}

func part2(input string) int {
	var lines = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	var boxes = parseLines(lines)
	var distances []float64 = make([]float64, len(boxes)*len(boxes))
	for i,box1 := range boxes{
		for j,box2 := range boxes{
			distances[getIndex(i, j, len(boxes))] = distance(box1, box2)
		}
	}
	var indexSorted = argSort(distances)
	var index int = len(boxes)
	var network []int = make([]int, len(boxes))
	for i := range boxes{
		network[i] = i
	}
	
	for {
		var line,column = getIndexes(indexSorted[index], len(boxes))
		var oldValue = network[column]
		var count int
		for k, valK := range network{
			if valK == network[line]{
				count++
			}
			if valK == oldValue{
				count++
				network[k] = network[line]
			}
		}
		var allSame = count==len(boxes)
		if allSame{
			return boxes[line].x * boxes[column].x
		}
		index++
	}
}

func main() {
	input, _ := os.ReadFile("input.txt")
	fmt.Println("--2025 day 08 solution--")
	start := time.Now()
	fmt.Println("part1 : ", part1(string(input)))
	fmt.Println(time.Since(start))
	start = time.Now()
	fmt.Println("part2 : ", part2(string(input)))
	fmt.Println(time.Since(start))
	
}
