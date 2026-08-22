package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type rotation struct {
	left     bool
	distance int
}

func parseRotations(input string) []rotation {
	var rotations []rotation
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		distance, err := strconv.Atoi(line[1:])
		if err != nil {
			log.Fatal(err)
		}
		rotations = append(rotations, rotation{left: line[0] == 'L', distance: distance})
	}
	return rotations
}

func solvePart1(input string) int {
	// why current is 50? because the dial starts at 50
	current := 50
	count := 0
	for _, r := range parseRotations(input) {
		if r.left {
			current = (current - r.distance) % 100
			if current < 0 {
				current += 100
			}
		} else {
			current = (current + r.distance) % 100
		}
		if current == 0 {
			count++
		}
	}
	return count
}

func solvePart2(input string) int {
	current := 50
	count := 0
	for _, r := range parseRotations(input) {
		if r.left {
			if current == 0 {
				count += r.distance / 100
			} else {
				count += (r.distance + 100 - current) / 100
			}
			current = (current - r.distance) % 100
			if current < 0 {
				current += 100
			}
		} else {
			count += (current + r.distance) / 100
			current = (current + r.distance) % 100
		}
	}
	return count
}

func main() {
	// read input from file
	data, err := os.ReadFile("input")
	if err != nil {
		log.Fatal(err)
	}
	// turn the input into a string and pass it to the solve functions
	input := string(data)
	fmt.Println("part 1:", solvePart1(input))
	fmt.Println("part 2:", solvePart2(input))
}
