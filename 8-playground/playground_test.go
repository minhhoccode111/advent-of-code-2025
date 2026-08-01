package main

import "testing"

const sample = `162,817,812
57,618,57
906,360,560
592,479,940
352,342,300
466,668,158
542,29,236
431,825,988
739,650,466
52,470,668
216,146,977
819,987,18
117,168,530
805,96,715
346,949,466
970,615,88
941,993,340
862,61,35
984,92,344
425,690,689
`

func TestPart1Sample(t *testing.T) {
	points, err := parsePoints(sample)
	if err != nil {
		t.Fatal(err)
	}
	if got := largestCircuitProduct(points, 10); got != 40 {
		t.Fatalf("largestCircuitProduct(sample) = %d, want 40", got)
	}
}

func TestSolvePart2Sample(t *testing.T) {
	if got := solvePart2(sample); got != 25272 {
		t.Fatalf("solvePart2(sample) = %d, want 25272", got)
	}
}
