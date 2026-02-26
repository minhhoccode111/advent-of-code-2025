package main

import (
	"bufio"
	"fmt"
	"laboratories/queue"
	"os"
	"strings"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func parseInput(path string) []string {
	file, err := os.Open(path)
	check(err)
	defer file.Close()

	var result []string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		result = append(result, line)
	}

	return result
}

func main() {
	lines := parseInput("input")

	splits := 0

	initRow := 0
	initCol := strings.IndexRune(lines[initRow], rune('S'))

	rows := len(lines)
	cols := len(lines[initRow])

	queue := queue.New[[2]int]()

	// a map to keep track of visited nodes
	visited := map[[2]int]struct{}{}

	// enqueue the initial position
	queue.Enqueue([2]int{initRow + 1, initCol})

	for !queue.IsEmpty() {
		curr := queue.Dequeue()
		r, c := curr[0], curr[1]

		if _, ok := visited[curr]; ok || r > rows-1 || c < 0 || c > cols-1 {
			continue
		}

		visited[curr] = struct{}{}

		s := string(lines[r][c])

		if s == "^" {
			splits++
			queue.Enqueue([2]int{r, c - 1})
			queue.Enqueue([2]int{r, c + 1})
			continue
		}

		// else s == "."
		queue.Enqueue([2]int{r + 1, c})
	}

	fmt.Println(splits)
}
