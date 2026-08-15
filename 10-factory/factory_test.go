package main

import "testing"

const sample = `[.##.] (3) (1,3) (2) (2,3) (0,2) (0,1) {3,5,4,7}
[...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}
[.###.#] (0,1,2,3,4) (0,3,4) (0,1,2,4,5) (1,2) {10,11,11,5,10,5}
`

func TestSolveSample(t *testing.T) {
	if got := solve(sample); got != 7 {
		t.Fatalf("solve(sample) = %d, want 7", got)
	}
}

func TestSolvePart2Sample(t *testing.T) {
	if got := solvePart2(sample); got != 33 {
		t.Fatalf("solvePart2(sample) = %d, want 33", got)
	}
}

func TestMinJoltagePresses(t *testing.T) {
	tests := []struct {
		name    string
		target  []int
		buttons [][]int
		want    int
	}{
		{
			name:    "first sample machine",
			target:  []int{3, 5, 4, 7},
			buttons: [][]int{{3}, {1, 3}, {2}, {2, 3}, {0, 2}, {0, 1}},
			want:    10,
		},
		{
			name:    "second sample machine",
			target:  []int{7, 5, 12, 7, 2},
			buttons: [][]int{{0, 2, 3, 4}, {2, 3}, {0, 4}, {0, 1, 2}, {1, 2, 3, 4}},
			want:    12,
		},
		{
			name:    "third sample machine",
			target:  []int{10, 11, 11, 5, 10, 5},
			buttons: [][]int{{0, 1, 2, 3, 4}, {0, 3, 4}, {0, 1, 2, 4, 5}, {1, 2}},
			want:    11,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := minJoltagePresses(tt.target, tt.buttons); got != tt.want {
				t.Fatalf("minJoltagePresses(%v, %v) = %d, want %d", tt.target, tt.buttons, got, tt.want)
			}
		})
	}
}

func TestMinPresses(t *testing.T) {
	tests := []struct {
		name    string
		target  int
		buttons []int
		want    int
	}{
		{name: "already off", target: 0, buttons: []int{1, 2, 4}, want: 0},
		{name: "first sample machine", target: 0b0110, buttons: []int{8, 10, 4, 12, 5, 3}, want: 2},
		{name: "single toggle", target: 0b100, buttons: []int{0b100}, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := minPresses(tt.target, tt.buttons); got != tt.want {
				t.Fatalf("minPresses(%d, %v) = %d, want %d", tt.target, tt.buttons, got, tt.want)
			}
		})
	}
}
