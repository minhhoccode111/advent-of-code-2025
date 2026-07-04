package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func parseGrid(input string) [][]byte {
	var grid [][]byte
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		grid = append(grid, []byte(line))
	}
	return grid
}

func countNeighbors(grid [][]byte, row, col int) int {
	count := 0
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr == 0 && dc == 0 {
				continue
			}
			r, c := row+dr, col+dc
			if r >= 0 && r < len(grid) && c >= 0 && c < len(grid[r]) && grid[r][c] == '@' {
				count++
			}
		}
	}
	return count
}

func solvePart1(input string) int {
	grid := parseGrid(input)
	count := 0
	for row := range grid {
		for col := range grid[row] {
			if grid[row][col] == '@' && countNeighbors(grid, row, col) < 4 {
				count++
			}
		}
	}
	return count
}

func solvePart2(input string) int {
	grid := parseGrid(input)
	removed := 0
	for {
		var accessible [][2]int
		for row := range grid {
			for col := range grid[row] {
				if grid[row][col] == '@' && countNeighbors(grid, row, col) < 4 {
					accessible = append(accessible, [2]int{row, col})
				}
			}
		}
		if len(accessible) == 0 {
			break
		}
		for _, cell := range accessible {
			grid[cell[0]][cell[1]] = '.'
		}
		removed += len(accessible)
	}
	return removed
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
