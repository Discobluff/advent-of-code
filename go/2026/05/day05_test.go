package main

import (
	_ "embed"
	"os"
	"strings"
	"testing"
)

func getInput(path string) []string {
	data, _ := os.ReadFile(path)
	return strings.Split(strings.TrimSuffix(string(data), "\n"), " ")
}

func TestPart1Input(t *testing.T) {
	result := part1(getInput("../../../inputs/2026/05/input.txt"))
	expected := 18827
	if result != expected {
		t.Errorf("Result is incorrect, got: %d, want: %d.", result, expected)
	}
}

func TestPart2Input(t *testing.T) {
	result := part2(getInput("../../../inputs/2026/05/input.txt"))
	expected := 40752998
	if result != expected {
		t.Errorf("Result is incorrect, got: %d, want: %d.", result, expected)
	}
}
