package main

import (
	"fmt"
	"log"
	"math/bits"
	"os"
	"strconv"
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
	total := 0
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		target, buttons := parseMachine(line)
		total += minPresses(target, buttons)
	}
	return total
}

func parseMachine(line string) (int, []int) {
	open := strings.IndexByte(line, '[')
	close := strings.IndexByte(line, ']')
	target := 0
	for i := open + 1; i < close; i++ {
		if line[i] == '#' {
			target |= 1 << uint(i-open-1)
		}
	}

	if brace := strings.IndexByte(line, '{'); brace >= 0 {
		line = line[:brace]
	}

	var buttons []int
	for {
		start := strings.IndexByte(line, '(')
		if start < 0 {
			break
		}
		end := strings.IndexByte(line[start:], ')')
		if end < 0 {
			break
		}
		end += start

		mask := 0
		for _, field := range strings.Split(line[start+1:end], ",") {
			n, err := strconv.Atoi(strings.TrimSpace(field))
			if err != nil {
				log.Fatal(err)
			}
			mask |= 1 << uint(n)
		}
		buttons = append(buttons, mask)
		line = line[end+1:]
	}
	return target, buttons
}

func minPresses(target int, buttons []int) int {
	if target == 0 {
		return 0
	}

	maxMask := target
	for _, button := range buttons {
		maxMask |= button
	}
	size := 1 << uint(bits.Len(uint(maxMask)))
	dist := make([]int, size)
	for i := range dist {
		dist[i] = -1
	}
	dist[0] = 0

	queue := make([]int, 0, size)
	queue = append(queue, 0)
	for head := 0; head < len(queue); head++ {
		state := queue[head]
		if state == target {
			return dist[state]
		}
		for _, button := range buttons {
			next := state ^ button
			if dist[next] == -1 {
				dist[next] = dist[state] + 1
				queue = append(queue, next)
			}
		}
	}
	return -1
}
