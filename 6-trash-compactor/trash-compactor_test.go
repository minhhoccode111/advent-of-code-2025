package main

import "testing"

const sample = `123 328  51 64 
 45 64  387 23 
  6 98  215 314
*   +   *   +  
`

func TestSolvePart1Sample(t *testing.T) {
	if got := solvePart1(sample); got != 4277556 {
		t.Fatalf("solvePart1(sample) = %d, want 4277556", got)
	}
}

func TestSolvePart2Sample(t *testing.T) {
	if got := solvePart2(sample); got != 3263827 {
		t.Fatalf("solvePart2(sample) = %d, want 3263827", got)
	}
}
