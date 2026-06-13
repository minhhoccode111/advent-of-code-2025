package main

import "testing"

const sample = `L68
L30
R48
L5
R60
L55
L1
L99
R14
L82
`

func TestSolvePart1Sample(t *testing.T) {
	if got := solvePart1(sample); got != 3 {
		t.Fatalf("solvePart1(sample) = %d, want 3", got)
	}
}

func TestSolvePart2Sample(t *testing.T) {
	if got := solvePart2(sample); got != 6 {
		t.Fatalf("solvePart2(sample) = %d, want 6", got)
	}
}

func TestSolvePart2FullTurns(t *testing.T) {
	if got := solvePart2("R1000\n"); got != 10 {
		t.Fatalf("solvePart2(R1000) = %d, want 10", got)
	}
}

func TestSolvePart2LeftCrossing(t *testing.T) {
	if got := solvePart2("L37\nL16\n"); got != 1 {
		t.Fatalf("solvePart2(L37,L16) = %d, want 1", got)
	}
}
