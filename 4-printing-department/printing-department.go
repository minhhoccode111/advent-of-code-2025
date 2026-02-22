package main

import (
	"bufio"
	"fmt"
	"os"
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

func countAccessible(lines []string) int {
	countAccessible := 0
	for i := range lines {
		for j, v := range lines[i] {
			countSurround := 0
			if string(v) != "@" {
				continue
			}

			lV := len(lines)
			lH := len(lines[i])

			top, bot, left, right := i-1, i+1, j-1, j+1

			topValid := top >= 0
			botValid := bot < lV
			leftValid := left >= 0
			rightValid := right < lH

			if topValid && string(lines[top][j]) == "@" {
				countSurround++
			}

			if botValid && string(lines[bot][j]) == "@" {
				countSurround++
			}

			if leftValid && string(lines[i][left]) == "@" {
				countSurround++
			}

			if rightValid && string(lines[i][right]) == "@" {
				countSurround++
			}

			if leftValid && topValid && string(lines[top][left]) == "@" {
				countSurround++
			}

			if rightValid && topValid && string(lines[top][right]) == "@" {
				countSurround++
			}

			if leftValid && botValid && string(lines[bot][left]) == "@" {
				countSurround++
			}

			if rightValid && botValid && string(lines[bot][right]) == "@" {
				countSurround++
			}

			if countSurround < 4 {
				countAccessible++
			}
		}
	}
	return countAccessible
}

func main() {
	lines := parseInput("input")
	result := countAccessible(lines)
	fmt.Println(result)
}
