package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type point struct {
	x, y int
}

func parsePoints(input string) []point {
	var points []point
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		first, second, ok := strings.Cut(line, ",")
		if !ok {
			log.Fatalf("invalid point: %s", line)
		}
		x, err := strconv.Atoi(first)
		if err != nil {
			log.Fatal(err)
		}
		y, err := strconv.Atoi(second)
		if err != nil {
			log.Fatal(err)
		}
		points = append(points, point{x: x, y: y})
	}
	return points
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func solvePart1(input string) int {
	points := parsePoints(input)
	best := 0
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			area := (abs(points[i].x-points[j].x) + 1) * (abs(points[i].y-points[j].y) + 1)
			if area > best {
				best = area
			}
		}
	}
	return best
}

func pointOnBoundary(points []point, px2, py2 int) bool {
	for i := range points {
		a, b := points[i], points[(i+1)%len(points)]
		if a.y == b.y {
			if 2*a.y == py2 && 2*min(a.x, b.x) <= px2 && px2 <= 2*max(a.x, b.x) {
				return true
			}
		} else if 2*a.x == px2 && 2*min(a.y, b.y) <= py2 && py2 <= 2*max(a.y, b.y) {
			return true
		}
	}
	return false
}

func rectangleInside(points []point, x1, y1, x2, y2 int) bool {
	if x1 > x2 {
		x1, x2 = x2, x1
	}
	if y1 > y2 {
		y1, y2 = y2, y1
	}

	for i := range points {
		a, b := points[i], points[(i+1)%len(points)]
		if a.y == b.y {
			if y1 < a.y && a.y < y2 {
				if max(a.x, b.x) > x1 && min(a.x, b.x) < x2 {
					return false
				}
			}
		} else if x1 < a.x && a.x < x2 {
			if max(a.y, b.y) > y1 && min(a.y, b.y) < y2 {
				return false
			}
		}
	}

	px2, py2 := x1+x2, y1+y2
	if pointOnBoundary(points, px2, py2) {
		return true
	}

	inside := false
	for i := range points {
		a, b := points[i], points[(i+1)%len(points)]
		if a.x != b.x {
			continue
		}
		lo, hi := min(a.y, b.y), max(a.y, b.y)
		if 2*lo <= py2 && py2 < 2*hi && 2*a.x > px2 {
			inside = !inside
		}
	}
	return inside
}

func solvePart2(input string) int {
	points := parsePoints(input)
	best := 0
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			area := (abs(points[i].x-points[j].x) + 1) * (abs(points[i].y-points[j].y) + 1)
			if area <= best {
				continue
			}
			if rectangleInside(points, points[i].x, points[i].y, points[j].x, points[j].y) {
				best = area
			}
		}
	}
	return best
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
