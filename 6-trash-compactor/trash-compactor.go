package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func parseWorksheet(input string) []string {
	var lines []string
	maxLen := 0
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		lines = append(lines, line)
		if len(line) > maxLen {
			maxLen = len(line)
		}
	}
	for i := range lines {
		if len(lines[i]) < maxLen {
			lines[i] += strings.Repeat(" ", maxLen-len(lines[i]))
		}
	}
	return lines
}

func isAllSpace(index int, lines []string) bool {
	for i := range lines {
		if lines[i][index] != ' ' {
			return false
		}
	}
	return true
}

func getMaxLen(lines []string) int {
	maxLen := 0
	for _, line := range lines {
		if len(line) > maxLen {
			maxLen = len(line)
		}
	}
	return maxLen
}

func extractProblem(prevIndex, currIndex int, lines []string) []string {
	result := []string{}
	for _, line := range lines {
		end := currIndex
		if currIndex == -1 {
			end = len(line)
		}
		result = append(result, strings.TrimSpace(line[prevIndex:end]))
	}
	return result
}

func parseProblems(lines []string) [][]string {
	result := [][]string{}
	prevIndex := 0
	maxLen := getMaxLen(lines)
	for i := 0; i < maxLen; i++ {
		if isAllSpace(i, lines) {
			result = append(result, extractProblem(prevIndex, i, lines))
			prevIndex = i + 1
		}
	}
	result = append(result, extractProblem(prevIndex, -1, lines))
	return result
}

func reduce[T any, U any](s []T, initial U, f func(U, T) U) U {
	acc := initial
	for _, v := range s {
		acc = f(acc, v)
	}
	return acc
}

func calculateResult(problems [][]string) uint64 {
	var sum uint64
	for _, problem := range problems {
		if len(problem) == 0 {
			continue
		}
		op := problem[len(problem)-1]
		nums := problem[:len(problem)-1]
		switch op {
		case "+":
			sum += reduce(nums, uint64(0), func(acc uint64, v string) uint64 {
				if v == "" {
					return acc
				}
				n, err := strconv.ParseUint(v, 10, 64)
				if err != nil {
					log.Fatal(err)
				}
				return acc + n
			})
		case "*":
			sum += reduce(nums, uint64(1), func(acc uint64, v string) uint64 {
				if v == "" {
					return acc
				}
				n, err := strconv.ParseUint(v, 10, 64)
				if err != nil {
					log.Fatal(err)
				}
				return acc * n
			})
		}
	}
	return sum
}

func solvePart1(input string) uint64 {
	return calculateResult(parseProblems(parseWorksheet(input)))
}

func solvePart2(input string) uint64 {
	lines := parseWorksheet(input)
	maxLen := getMaxLen(lines)
	var total uint64
	prev := 0
	for col := 0; col <= maxLen; col++ {
		if col < maxLen && !isAllSpace(col, lines) {
			continue
		}
		if col == prev {
			prev = col + 1
			continue
		}

		op := byte(0)
		for c := prev; c < col; c++ {
			ch := lines[len(lines)-1][c]
			if ch == '+' || ch == '*' {
				op = ch
			}
		}

		if op != 0 {
			var nums []uint64
			for c := prev; c < col; c++ {
				var digits strings.Builder
				for row := 0; row < len(lines)-1; row++ {
					if lines[row][c] != ' ' {
						digits.WriteByte(lines[row][c])
					}
				}
				if digits.Len() > 0 {
					n, err := strconv.ParseUint(digits.String(), 10, 64)
					if err != nil {
						log.Fatal(err)
					}
					nums = append(nums, n)
				}
			}
			if len(nums) > 0 {
				if op == '+' {
					total += reduce(nums, uint64(0), func(acc, n uint64) uint64 { return acc + n })
				} else {
					total += reduce(nums, uint64(1), func(acc, n uint64) uint64 { return acc * n })
				}
			}
		}
		prev = col + 1
	}
	return total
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
