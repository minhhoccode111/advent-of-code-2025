package main

import "testing"

const sample = `7,1
11,1
11,7
9,7
9,5
2,5
2,3
7,3
`

func TestSolvePart1Sample(t *testing.T) {
	if got := solvePart1(sample); got != 50 {
		t.Fatalf("solvePart1(sample) = %d, want 50", got)
	}
}

func TestSolvePart2Sample(t *testing.T) {
	if got := solvePart2(sample); got != 24 {
		t.Fatalf("solvePart2(sample) = %d, want 24", got)
	}
}
