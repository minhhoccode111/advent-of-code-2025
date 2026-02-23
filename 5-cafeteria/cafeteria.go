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

func parseInput(path string) (ids []uint64, ranges [][2]uint64) {
	file, err := os.Open(path)
	check(err)
	defer file.Close()
	isIds := false
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			isIds = true
			continue
		}
		if isIds {
			id, err := strconv.ParseUint(line, 10, 64)
			check(err)
			ids = append(ids, id)
		} else {
			splited := strings.Split(line, "-")
			first, _ := strconv.ParseUint(splited[0], 10, 64)
			second, _ := strconv.ParseUint(splited[1], 10, 64)
			ranges = append(ranges, [2]uint64{first, second})
		}
	}
	return
}

func isInRanges(id uint64, ranges [][2]uint64) bool {
	for _, v := range ranges {
		if id >= v[0] && id <= v[1] {
			return true
		}
	}
	return false
}

func main() {
	var sum uint64
	ids, ranges := parseInput("input")
	for _, v := range ids {
		if isInRanges(v, ranges) {
			sum++
		}
	}
	fmt.Println(sum)
}
