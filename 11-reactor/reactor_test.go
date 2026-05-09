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

func TestSolveSample(t *testing.T) {
	if got := solve(sample); got != 5 {
		t.Fatalf("solve(sample) = %d, want 5", got)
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
