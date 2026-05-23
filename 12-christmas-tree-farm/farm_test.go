package main

import "testing"

const sample = `0:
###
##.
##.

1:
###
##.
.##

2:
.##
###
##.

3:
##.
###
##.

4:
###
#..
###

5:
###
.#.
###

4x4: 0 0 0 0 2 0
12x5: 1 0 1 0 2 2
12x5: 1 0 1 0 3 2
`

func TestSolveSample(t *testing.T) {
	if got := solve(sample); got != 2 {
		t.Fatalf("solve(sample) = %d, want 2", got)
	}
}

func TestParseAndRegionFits(t *testing.T) {
	shapes, regions := parse(sample)
	if len(shapes) != 6 {
		t.Fatalf("parsed %d shapes, want 6", len(shapes))
	}
	wantAreas := []int{7, 7, 7, 7, 7, 7}
	for i, want := range wantAreas {
		if shapes[i].area != want {
			t.Fatalf("shapes[%d].area = %d, want %d", i, shapes[i].area, want)
		}
	}
	if len(regions) != 3 {
		t.Fatalf("parsed %d regions, want 3", len(regions))
	}
	for i, want := range []bool{true, true, false} {
		if got := regionFits(regions[i], shapes); got != want {
			t.Fatalf("regionFits(regions[%d]) = %t, want %t", i, got, want)
		}
	}
}
