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

func getInt(s string) int {
	n, err := strconv.Atoi(s)
	check(err)
	return n
}

func parseInput(path string) []string {
	var result []string
	file, err := os.Open(path)
	check(err)
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		result = append(result, line)
	}
	err = scanner.Err()
	check(err)
	return result
}

func twoLargestBatteries(line string) int {
	l1 := -1
	l1Index := -1
	for i, v := range line {
		if n := getInt(string(v)); n > l1 {
			l1 = n
			l1Index = i
		}
	}
	lastIndex := len(line) - 1
	l2 := -1
	if l1Index == lastIndex {
		for i := lastIndex - 1; i >= 0; i-- {
			if n := getInt(string(line[i])); n > l2 {
				l2 = n
			}
		}
		return l2*10 + l1
	} else {
		for i := l1Index + 1; i < len(line); i++ {
			if n := getInt(string(line[i])); n > l2 {
				l2 = n
			}
		}
		return l1*10 + l2
	}
}

func main() {
	sum := 0
	lines := parseInput("input")

	for _, v := range lines {
		sum += twoLargestBatteries(v)
	}

	fmt.Println(sum)
}
