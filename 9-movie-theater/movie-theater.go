package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	f, err := os.Open("input")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	points := make([][2]int, 0)
	for sc.Scan() {
		line := sc.Text()
		tmp := strings.Split(line, ",")
		if len(tmp) != 2 {
			log.Fatal("invalid input")
		}
		n1, err := strconv.Atoi(tmp[0])
		if err != nil {
			log.Fatal("invalid input")
		}
		n2, err := strconv.Atoi(tmp[1])
		if err != nil {
			log.Fatal("invalid input")
		}
		points = append(points, [2]int{n1, n2})
	}
	if err := sc.Err(); err != nil {
		log.Fatal(err)
	}
	var result int
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			x1, y1 := points[i][0], points[i][1]
			x2, y2 := points[j][0], points[j][1]
			area := (abs(x1-x2) + 1) * (abs(y1-y2) + 1)
			result = max(result, area)
		}
	}
	fmt.Println(result)
}

func abs[T ~int | ~int64 | ~float64](x T) T {
	if x < 0 {
		return -x
	}
	return x
}
