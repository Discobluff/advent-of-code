package main

import (
	_ "embed"
	"os"
	"strings"
	"testing"
)

func getInput(path string) []string {
	data, _ := os.ReadFile(path)
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

func TestPart1Input(t *testing.T) {
	result := part1(getInput("../../../inputs/2026/01/input.txt"))
	expected := 118738980
	if result != expected {
		t.Errorf("Result is incorrect, got: %d, want: %d.", result, expected)
	}
}

func TestPart2Input(t *testing.T) {
	result := part2(getInput("../../../inputs/2026/01/input.txt"))
	expected := 151461720
	if result != expected {
		t.Errorf("Result is incorrect, got: %d, want: %d.", result, expected)
	}
}
