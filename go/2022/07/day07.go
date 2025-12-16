package main

import (
	_ "embed"
	"fmt"
	"strings"
	"time"
)

//go:embed input.txt
var input string

type Tree struct {
	node     string
	size     int
	children []Tree
}

func add(tree Tree, node string, t Tree) Tree {
	if node == tree.node {
		tree.children = append(tree.children, t)
		return tree
	}
	for i, child := range tree.children {
		tree.children[i] = add(child, node, t)
	}
	return tree

}

func findParent(tree Tree, node string) (string, bool) {
	for _, child := range tree.children {
		if child.node == node {
			return tree.node, true
		}
	}
	for _, child := range tree.children {
		var res, ok = findParent(child, node)
		if ok {
			return res, true
		}
	}
	return "", false
}

func sizeTree(tree Tree) int {
	var res = tree.size
	for _, t := range tree.children {
		res += sizeTree(t)
	}
	return res
}

func findDirectory(tree Tree) int {
	var res int
	var size = sizeTree(tree)
	if size < 100000 && tree.size == 0 {
		res = size
	}
	for _, child := range tree.children {
		res += findDirectory(child)
	}
	return res
}

func buildTree(commands []string) Tree {
	var tree = Tree{"/", 0, nil}
	var currentDirectory string = "/"
	for _, command := range commands {
		if command[0] == '$' {
			if command[2] == 'c' {
				if command == "$ cd .." {
					currentDirectory, _ = findParent(tree, currentDirectory)
				} else {
					fmt.Sscanf(command, "$ cd %s", &currentDirectory)
				}
			}
		} else {
			if command[0] == 'd' {
				var directory string
				fmt.Sscanf(command, "dir %s", &directory)
				tree = add(tree, currentDirectory, Tree{directory, 0, nil})
			} else {
				var file string
				var size int
				fmt.Sscanf(command, "%d %s", &size, &file)
				tree = add(tree, currentDirectory, Tree{file, size, nil})
			}
		}
	}
	return tree
}

type File struct {
	name string
	size int
}

func part1(input string) int {
	var lines = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	var tree = buildTree(lines)
	fmt.Println(tree)
	return findDirectory(tree)
}

// func part2(input string) int {
// 	var lines = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
// 	var res int
// 	return res
// }

func main() {
	fmt.Println("--2022 day 07 solution--")
	start := time.Now()
	fmt.Println("part1 : ", part1(input))
	fmt.Println(time.Since(start))
	// start = time.Now()
	// fmt.Println("part2 : ", part2(input))
	// fmt.Println(time.Since(start))
}
