package main

import (
	_ "embed"
	"os"
	"strings"
	"testing"
)

func getInput(path string) []string {
	data, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	return lines
}

func TestPart1Input(t *testing.T) {
	result := part1(getInput("../../../inputs/2026/03/input.txt"))
	expected := 281
	if result != expected {
		t.Errorf("Result is incorrect, got: %d, want: %d.", result, expected)
	}
}

func TestPart2Input(t *testing.T) {
	result := part2(getInput("../../../inputs/2026/03/input.txt"))
	expected := 944
	if result != expected {
		t.Errorf("Result is incorrect, got: %d, want: %d.", result, expected)
	}
}
