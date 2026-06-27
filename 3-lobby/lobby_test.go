package main

import "testing"

const sample = `98765432111111
81111111111119
234234234234278
81818191112111
`

func TestSolvePart1Sample(t *testing.T) {
	if got := solvePart1(sample); got != 357 {
		t.Fatalf("solvePart1(sample) = %d, want 357", got)
	}
}

func TestSolvePart2Sample(t *testing.T) {
	const part2Sample = `987654321111111
811111111111119
234234234234278
818181911112111
`
	if got := solvePart2(part2Sample); got != 3121910778619 {
		t.Fatalf("solvePart2(sample) = %d, want 3121910778619", got)
	}
}
