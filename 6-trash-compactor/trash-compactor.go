package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

// parseInput reads a file with really long lines, so we need to customize the buffer of the scanner
func parseInput(path string) []string {
	file, err := os.Open(path)
	check(err)
	defer file.Close()

	scanner := bufio.NewScanner(file)
	const maxCapacity = 10 * 1024 * 1024
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)

	lines := []string{}
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

func isAllSpace(index int, lines []string) bool {
	for i := range lines {
		if string(lines[i][index]) != " " {
			return false
		}
	}
	return true
}

func getMaxLen(lines []string) int {
	maxLen := 0
	for _, v := range lines {
		if len(v) > maxLen {
			maxLen = len(v)
		}
	}
	return maxLen
}

func extractProblem(prevIndex, currIndex int, lines []string) []string {
	result := []string{}
	for _, v := range lines {
		end := currIndex
		// if currIndex is -1, that means the last problem, so cut to the last char
		if currIndex == -1 {
			end = len(v)
		}
		curr := strings.TrimSpace(v[prevIndex:end])
		result = append(result, curr)
	}
	return result
}

func parseProblems(lines []string) [][]string {
	result := [][]string{}
	prevIndex := 0
	maxLen := getMaxLen(lines)
	for i := range maxLen {
		if isAllSpace(i, lines) {
			curr := extractProblem(prevIndex, i, lines)
			result = append(result, curr)
			prevIndex = i
		}
	}
	// the last problem need to be added manually, because there is no column of spaces
	curr := extractProblem(prevIndex, -1, lines)
	result = append(result, curr)
	return result
}

func calculateResult(problems [][]string) uint64 {
	var sum uint64
	for _, v := range problems {
		op := v[len(v)-1]
		switch op {
		case "+":
			nums := v[:len(v)-1]
			sum += reduce(nums, 0, func(acc uint64, v string) uint64 {
				curr, err := strconv.ParseUint(v, 10, 64)
				check(err)
				return acc + curr
			})
		case "*":
			nums := v[:len(v)-1]
			sum += reduce(nums, 1, func(acc uint64, v string) uint64 {
				curr, err := strconv.ParseUint(v, 10, 64)
				check(err)
				return acc * curr
			})
		default:
			panic(op)
		}
	}
	return sum
}

// reduce is a simplified version of Array.reduce in javascript
func reduce[T any, U any](s []T, ini U, f func(U, T) U) U {
	acc := ini
	for _, v := range s {
		acc = f(acc, v)
	}
	return acc
}

func main() {
	lines := parseInput("input")
	problems := parseProblems(lines)
	sum := calculateResult(problems)
	fmt.Println(sum)
}
