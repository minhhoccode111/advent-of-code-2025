package main

import "testing"

const sample = `11-22,95-115,998-1012,1188511880-1188511890,222220-222224,1698522-1698528,446443-446449,38593856-38593862,565653-565659,824824821-824824827,2121212118-2121212124`

func TestSolvePart1Sample(t *testing.T) {
	if got := solvePart1(sample); got != 1227775554 {
		t.Fatalf("solvePart1(sample) = %d, want 1227775554", got)
	}
}

func TestSolvePart2Sample(t *testing.T) {
	if got := solvePart2(sample); got != 4174379265 {
		t.Fatalf("solvePart2(sample) = %d, want 4174379265", got)
	}
}

func TestSolvePart2SingleRanges(t *testing.T) {
	tests := []struct {
		input string
		want  uint64
	}{
		{input: "11-22", want: 33},
		{input: "95-115", want: 210},
		{input: "998-1012", want: 2009},
	}

	for _, tt := range tests {
		if got := solvePart2(tt.input); got != tt.want {
			t.Fatalf("solvePart2(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}
