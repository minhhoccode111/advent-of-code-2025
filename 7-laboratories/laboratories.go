package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"laboratories/queue"
)

func parseManifold(input string) []string {
	var lines []string
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimRight(line, "\r")
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func findStart(lines []string) (int, int) {
	for row, line := range lines {
		if col := strings.IndexByte(line, 'S'); col >= 0 {
			return row, col
		}
	}
	log.Fatal("start not found")
	return -1, -1
}

func countSplits(lines []string) int {
	startRow, startCol := findStart(lines)
	rows, cols := len(lines), len(lines[0])
	splits := 0

	q := queue.New[[2]int]()
	visited := map[[2]int]struct{}{}
	q.Enqueue([2]int{startRow + 1, startCol})

	for !q.IsEmpty() {
		cell := q.Dequeue()
		row, col := cell[0], cell[1]
		if _, ok := visited[cell]; ok || row < 0 || row >= rows || col < 0 || col >= cols {
			continue
		}
		visited[cell] = struct{}{}

		if lines[row][col] == '^' {
			splits++
			q.Enqueue([2]int{row, col - 1})
			q.Enqueue([2]int{row, col + 1})
			continue
		}
		q.Enqueue([2]int{row + 1, col})
	}
	return splits
}

func countTimelines(lines []string) uint64 {
	startRow, startCol := findStart(lines)
	rows, cols := len(lines), len(lines[0])
	memo := make([][]uint64, rows)
	seen := make([][]bool, rows)
	for row := range memo {
		memo[row] = make([]uint64, cols)
		seen[row] = make([]bool, cols)
	}

	var walk func(row, col int) uint64
	walk = func(row, col int) uint64 {
		if row >= rows || col < 0 || col >= cols {
			return 1
		}
		if seen[row][col] {
			return memo[row][col]
		}
		seen[row][col] = true
		if lines[row][col] == '^' {
			memo[row][col] = walk(row, col-1) + walk(row, col+1)
		} else {
			memo[row][col] = walk(row+1, col)
		}
		return memo[row][col]
	}
	return walk(startRow+1, startCol)
}

func solvePart1(input string) int {
	return countSplits(parseManifold(input))
}

func solvePart2(input string) uint64 {
	return countTimelines(parseManifold(input))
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
