package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	file, err := os.Open("input")
	check(err)

	defer file.Close()

	counter := 0
	current := 50
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		char := line[:1]
		numStr := line[1:]

		num, err := strconv.Atoi(numStr)
		check(err)

		switch char {
		case "L":
			current = current + (100 - (num % 100))
		case "R":
			current = current + num
		default:
			panic("Invalid char: " + char)
		}

		current %= 100

		if current == 0 {
			counter++
		}
	}

	err = scanner.Err()
	check(err)

	fmt.Println(counter)
}
