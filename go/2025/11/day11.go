package main

import (
	_ "embed"
	"fmt"
	"os"

	"strings"
	"time"

	"github.com/Discobluff/advent-of-code/go/utils/set"
)

func parse(lines []string)(map[string][]string,[]string){
	var res1 map[string][]string = make(map[string][]string)
	var res2 []string = make([]string, len(lines))
	for i,line := range lines{
		var split1 = strings.Split(line, ": ")
		var split2 = strings.Split(split1[1]," ")
		res1[split1[0]] = split2
		res2[i] = split1[0]
	}
	return res1,res2
}

func setCopy(s set.Set[string])set.Set[string]{
	var res = set.DefSet[string]()
	for val := range s{
		set.Add(res,val)
	}
	return res
}

func printSet(s set.Set[string]){
	println("Print SET")
	for val := range s{
		println(val)
	}
}

func explore(connections map[string][]string, currentNode string, end string, visited set.Set[string])int{
	if currentNode == end{
		return 1;
	}
	var res int
	for _,next := range connections[currentNode]{
		if !set.In(visited, next){
			var newSet = setCopy(visited)
			set.Add(newSet, next)
			res += explore(connections, next, end, newSet)
		}
	}
	return res
}

func explore2(connections map[string][]string, currentNode string, end string, visited set.Set[string], indexesNodes map[string]int , paths [][]int)int{
	if paths[indexesNodes[currentNode]][indexesNodes[end]] != -1{
		return paths[indexesNodes[currentNode]][indexesNodes[end]]
	}
	var res int
	for _,next := range connections[currentNode]{
		if !set.In(visited, next){
			var newSet = setCopy(visited)
			set.Add(newSet, next)
			res += explore2(connections, next, end, newSet, indexesNodes, paths)
		}
	}

	paths[indexesNodes[currentNode]][indexesNodes[end]] = res
	return res
}

func part1(input string) int {
	var lines = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	var connections,_ = parse(lines)
	var start = "you"
	var end = "out"
	return explore(connections, start, end, set.DefSet[string]())
}

func buildEmptyPaths(nodes []string)[][]int{
var paths [][]int = make([][]int, len(nodes)+1)
	for i := range nodes{
		paths[i] = make([]int, len(nodes)+1)
		for j := range nodes{
			paths[i][j] = -1
		}
		paths[i][len(nodes)] = -1
	}
	paths[len(nodes)] = make([]int, len(nodes)+1)
	for i := range len(nodes)+1{
		paths[len(nodes)][i] = -1
	}
	return paths
}

func solvePart2(connections map[string][]string, nodes []string, start string, end string) int {
	var paths = buildEmptyPaths(nodes)

	var indexes map[string]int = make(map[string]int)
	for i,node := range nodes{
		indexes[node] = i
	}
	indexes["out"] = len(nodes)
	for index, node := range nodes{
		for _,next := range connections[node]{
			var indexNext = indexes[next]
			paths[index][indexNext] = 1
		}
	}
	return explore2(connections, start, end, set.DefSet[string](), indexes, paths)
}

func part2(input string) int {
	var lines = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	var connections, nodes = parse(lines)
	var svrToFft = solvePart2(connections, nodes, "svr", "fft")
	var fftToDac = solvePart2(connections, nodes, "fft", "dac")
	var dacToOut = solvePart2(connections, nodes, "dac", "out")
	var svrToDac = solvePart2(connections, nodes, "svr", "dac")
	var dacToFft = solvePart2(connections, nodes, "dac", "fft")
	var fftToOut = solvePart2(connections, nodes, "fft", "out")
	return svrToFft*fftToDac*dacToOut + svrToDac*dacToFft*fftToOut
}

func main() {
	input, _ := os.ReadFile("input.txt")
	fmt.Println("--2025 day 11 solution--")
	start := time.Now()
	fmt.Println("part1 : ", part1(string(input)))
	fmt.Println(time.Since(start))
	start = time.Now()
	fmt.Println("part2 : ", part2(string(input)))
	fmt.Println(time.Since(start))
}
