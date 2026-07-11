package main

import "testing"

const sample = `3-5
10-14
16-20
12-18

1
5
8
11
17
32
`

func TestSolvePart1Sample(t *testing.T) {
	if got := solvePart1(sample); got != 3 {
		t.Fatalf("solvePart1(sample) = %d, want 3", got)
	}
}

func TestSolvePart2Sample(t *testing.T) {
	if got := solvePart2(sample); got != 14 {
		t.Fatalf("solvePart2(sample) = %d, want 14", got)
	}
}
