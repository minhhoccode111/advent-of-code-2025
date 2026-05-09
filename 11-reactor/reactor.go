package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("input")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(solve(string(data)))
}

func solve(input string) int {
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
	return countPaths(graph, "you", "out")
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
