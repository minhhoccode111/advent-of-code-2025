package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func maxJoltage(line string, count int) int64 {
	start := 0
	var result int64
	for position := 0; position < count; position++ {
		end := len(line) - (count - position)
		best := start
		for i := start; i <= end; i++ {
			if line[i] > line[best] {
				best = i
			}
		}
		result = result*10 + int64(line[best]-'0')
		start = best + 1
	}
	return result
}

func batteryBanks(input string) []string {
	var banks []string
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			banks = append(banks, line)
		}
	}
	return banks
}

func solvePart1(input string) int64 {
	var total int64
	for _, bank := range batteryBanks(input) {
		total += maxJoltage(bank, 2)
	}
	return total
}

func solvePart2(input string) int64 {
	var total int64
	for _, bank := range batteryBanks(input) {
		total += maxJoltage(bank, 12)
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
