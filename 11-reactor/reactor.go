package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func buildGraph(input string) map[string][]string {
	graph := make(map[string][]string)
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		name, outputs, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		graph[strings.TrimSpace(name)] = strings.Fields(outputs)
	}
	return graph
}

func solvePart1(input string) int {
	return countPaths(buildGraph(input), "you", "out")
}

func solvePart2(input string) uint64 {
	return countRequiredPaths(buildGraph(input), "svr", "out")
}

func countPaths(graph map[string][]string, start, end string) int {
	memo := make(map[string]int)
	var count func(string) int
	count = func(device string) int {
		if device == end {
			return 1
		}
		if paths, ok := memo[device]; ok {
			return paths
		}

		paths := 0
		for _, next := range graph[device] {
			paths += count(next)
		}
		memo[device] = paths
		return paths
	}
	return count(start)
}

func countRequiredPaths(graph map[string][]string, start, end string) uint64 {
	type state struct {
		device string
		mask   uint8
	}
	memo := make(map[state]uint64)

	var count func(string, uint8) uint64
	count = func(device string, mask uint8) uint64 {
		switch device {
		case "dac":
			mask |= 1
		case "fft":
			mask |= 2
		}
		if device == end {
			if mask == 3 {
				return 1
			}
			return 0
		}

		key := state{device: device, mask: mask}
		if paths, ok := memo[key]; ok {
			return paths
		}

		var paths uint64
		for _, next := range graph[device] {
			paths += count(next, mask)
		}
		memo[key] = paths
		return paths
	}

	return count(start, 0)
}

func main() {
	data, err := os.ReadFile("input")
	if err != nil {
		log.Fatal(err)
	}
	input := string(data)
	fmt.Println("part 1:", solvePart1(input))
	fmt.Println("part 2:", solvePart2(input))
}
