package main

import (
	_ "embed"
	"os"
	"strings"
	"testing"
)

func getInput1(path string) []string {
	data, _ := os.ReadFile(path)
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

func getInput2(path string) string {
	data, _ := os.ReadFile(path)
	return strings.ReplaceAll(strings.TrimSuffix(string(data), "\n"), "\n", "")
}

func TestPart1Input(t *testing.T) {
	result := part1(getInput1("../../../inputs/2026/04/input.txt"))
	expected := 7931
	if result != expected {
		t.Errorf("Result is incorrect, got: %d, want: %d.", result, expected)
	}
}

func TestPart2Input(t *testing.T) {
	result := part2(getInput2("../../../inputs/2026/04/input.txt"))
	expected := 1591
	if result != expected {
		t.Errorf("Result is incorrect, got: %d, want: %d.", result, expected)
	}
}
