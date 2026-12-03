package main

import (
	_ "embed"
	"os"
	"testing"
)

func getInput(path string) []byte {
	data, _ := os.ReadFile(path)
	return data
}

func TestPart1Input(t *testing.T) {
	result,_ := solve(getInput("../../../inputs/2026/02/input.txt"))
	expected := 3798
	if result != expected {
		t.Errorf("Result is incorrect, got: %d, want: %d.", result, expected)
	}
}

func TestPart2Input(t *testing.T) {
	_, result := solve(getInput("../../../inputs/2026/02/input.txt"))
	expected := 6313
	if result != expected {
		t.Errorf("Result is incorrect, got: %d, want: %d.", result, expected)
	}
}
