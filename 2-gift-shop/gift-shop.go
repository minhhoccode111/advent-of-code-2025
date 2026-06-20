package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type idRange struct {
	first uint64
	last  uint64
}

func parseRanges(input string) []idRange {
	var ranges []idRange
	for _, part := range strings.Split(strings.TrimSpace(input), ",") {
		first, last, ok := strings.Cut(part, "-")
		if !ok {
			log.Fatalf("invalid range: %s", part)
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
	return ranges
}

func maxRangeEnd(ranges []idRange) uint64 {
	var result uint64
	for _, r := range ranges {
		if r.last > result {
			result = r.last
		}
	}
	return result
}

func inAnyRange(id uint64, ranges []idRange) bool {
	for _, r := range ranges {
		if id >= r.first && id <= r.last {
			return true
		}
	}
	return false
}

func sumInvalidIDs(ranges []idRange, exactlyTwice bool) uint64 {
	maxID := maxRangeEnd(ranges)
	maxDigits := len(strconv.FormatUint(maxID, 10))
	invalid := make(map[uint64]struct{})

	for patternLen := 1; patternLen <= maxDigits/2; patternLen++ {
		firstPattern := uint64(1)
		for i := 1; i < patternLen; i++ {
			firstPattern *= 10
		}
		lastPattern := firstPattern*10 - 1

		for pattern := firstPattern; pattern <= lastPattern; pattern++ {
			base := strconv.FormatUint(pattern, 10)
			maxRepeats := maxDigits / patternLen
			if exactlyTwice {
				maxRepeats = 2
			}
			for repeats := 2; repeats <= maxRepeats; repeats++ {
				id, err := strconv.ParseUint(strings.Repeat(base, repeats), 10, 64)
				if err != nil {
					log.Fatal(err)
				}
				if id <= maxID {
					invalid[id] = struct{}{}
				}
			}
		}
	}

	var sum uint64
	for id := range invalid {
		if inAnyRange(id, ranges) {
			sum += id
		}
	}
	return sum
}

func solvePart1(input string) uint64 {
	return sumInvalidIDs(parseRanges(input), true)
}

func solvePart2(input string) uint64 {
	return sumInvalidIDs(parseRanges(input), false)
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
