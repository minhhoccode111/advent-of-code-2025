package main

import "testing"

const sample = `aaa: you hhh
you: bbb ccc
bbb: ddd eee
ccc: ddd eee fff
ddd: ggg
eee: out
fff: out
ggg: out
hhh: ccc fff iii
iii: out
`

func TestSolvePart1Sample(t *testing.T) {
	if got := solvePart1(sample); got != 5 {
		t.Fatalf("solvePart1(sample) = %d, want 5", got)
	}
}

func TestSolvePart2Sample(t *testing.T) {
	const part2Sample = `svr: aaa bbb
aaa: fft
fft: ccc
bbb: tty
tty: ccc
ccc: ddd eee
ddd: hub
hub: fff
eee: dac
dac: fff
fff: ggg hhh
ggg: out
hhh: out
`
	if got := solvePart2(part2Sample); got != 2 {
		t.Fatalf("solvePart2(sample) = %d, want 2", got)
	}
}

func TestCountPaths(t *testing.T) {
	graph := map[string][]string{
		"you": {"a", "b"},
		"a":   {"out"},
		"b":   {"a", "out"},
		"out": nil,
	}
	if got := countPaths(graph, "you", "out"); got != 3 {
		t.Fatalf("countPaths() = %d, want 3", got)
	}
}
