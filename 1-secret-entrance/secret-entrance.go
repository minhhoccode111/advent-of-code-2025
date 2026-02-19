package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	file, _ := os.Open("input")
	defer func() { _ = file.Close() }()
	counter := 0
	current := 50
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		char := line[:1]
		numStr := line[1:]
		num, _ := strconv.Atoi(numStr)
		switch char {
		case "L":
			current = (current + (100 - (num % 100))) % 100
		case "R":
			current = (current + num) % 100
		default:
			panic("Invalid char: " + char)
		}
		if current == 0 {
			counter++
		}
	}
	fmt.Println(counter)
}
