package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

type idRange struct {
	first uint64
	last  uint64
}

func parseDatabase(input string) ([]uint64, []idRange) {
	var ids []uint64
	var ranges []idRange
	available := false
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			available = true
			continue
		}
		if available {
			id, err := strconv.ParseUint(line, 10, 64)
			if err != nil {
				log.Fatal(err)
			}
			ids = append(ids, id)
			continue
		}
		first, last, ok := strings.Cut(line, "-")
		if !ok {
			log.Fatalf("invalid range: %s", line)
		}
		lo, err := strconv.ParseUint(first, 10, 64)
		if err != nil {
			log.Fatal(err)
		}
		hi, err := strconv.ParseUint(last, 10, 64)
		if err != nil {
			log.Fatal(err)
		}
		ranges = append(ranges, idRange{first: lo, last: hi})
	}
	return ids, ranges
}

func isFresh(id uint64, ranges []idRange) bool {
	for _, r := range ranges {
		if id >= r.first && id <= r.last {
			return true
		}
	}
	return false
}

func solvePart1(input string) int {
	ids, ranges := parseDatabase(input)
	count := 0
	for _, id := range ids {
		if isFresh(id, ranges) {
			count++
		}
	}
	return count
}

func mergeRanges(ranges []idRange) []idRange {
	sorted := append([]idRange(nil), ranges...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].first < sorted[j].first
	})

	var merged []idRange
	for _, r := range sorted {
		if len(merged) == 0 || r.first > merged[len(merged)-1].last+1 {
			merged = append(merged, r)
			continue
		}
		if r.last > merged[len(merged)-1].last {
			merged[len(merged)-1].last = r.last
		}
	}
	return merged
}

func solvePart2(input string) uint64 {
	_, ranges := parseDatabase(input)
	var count uint64
	for _, r := range mergeRanges(ranges) {
		count += r.last - r.first + 1
	}
	return count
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
