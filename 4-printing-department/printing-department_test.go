package main

import "testing"

const sample = `..@@.@@@@.
@@@.@.@.@@
@@@@@.@.@@
@.@@@@..@.
@@.@@@@.@@
.@@@@@@@.@
.@.@.@.@@@
@.@@@.@@@@
.@@@@@@@@.
@.@.@@@.@.
`

func TestSolvePart1Sample(t *testing.T) {
	if got := solvePart1(sample); got != 13 {
		t.Fatalf("solvePart1(sample) = %d, want 13", got)
	}
}

func TestSolvePart2Sample(t *testing.T) {
	if got := solvePart2(sample); got != 43 {
		t.Fatalf("solvePart2(sample) = %d, want 43", got)
	}
}
