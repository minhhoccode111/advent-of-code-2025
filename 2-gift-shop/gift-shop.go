package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

// check is a helper function to panic if an error occurs
func check(err error) {
	if err != nil {
		panic(err)
	}
}

// readLine reads a single line from the input file
func readLine() string {
	file, err := os.Open("input")
	check(err)
	defer file.Close()

	var line string

	scanner := bufio.NewScanner(file)
	if scanner.Scan() {
		line = scanner.Text()
	}

	err = scanner.Err()
	check(err)

	return line
}

// isInvalidId checks if an id is invalid
func isInvalidId(n uint64) bool {
	s := strconv.FormatUint(n, 10)
	l := len(s)
	if s[:l/2] == s[l/2:] {
		return true
	}

	return false
}

// findInvalidIds takes a range and finds the invalid ids and send to a channel
func findInvalidIds(v string, ch chan<- uint64) {
	s := strings.Split(v, "-")

	start, err := strconv.ParseUint(s[0], 10, 64)
	check(err)

	end, err := strconv.ParseUint(s[1], 10, 64)
	check(err)

	for i := start; i <= end; i++ {
		if isInvalidId(i) {
			ch <- i
		}
	}
}

func main() {
	line := readLine()
	ranges := strings.SplitSeq(line, ",")
	invalidIdsCh := make(chan uint64)
	var wg sync.WaitGroup

	for v := range ranges {
		wg.Go(func() {
			findInvalidIds(v, invalidIdsCh)
		})
	}

	go func() {
		wg.Wait()
		close(invalidIdsCh)
	}()

	var sum uint64
	for v := range invalidIdsCh {
		sum += v
	}

	fmt.Println(sum)
}
