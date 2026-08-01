package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"

	unionfind "playground/union-find"
)

type Point struct {
	X, Y, Z int
}

type Pair struct {
	A, B   int
	DistSq float64
}

func parsePoints(input string) ([]Point, error) {
	var points []Point
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) != 3 {
			return nil, fmt.Errorf("invalid input line: %s", line)
		}
		x, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, err
		}
		y, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, err
		}
		z, err := strconv.Atoi(parts[2])
		if err != nil {
			return nil, err
		}
		points = append(points, Point{X: x, Y: y, Z: z})
	}
	return points, nil
}

func squaredEuclideanDistance(p1, p2 Point) float64 {
	dx := float64(p1.X - p2.X)
	dy := float64(p1.Y - p2.Y)
	dz := float64(p1.Z - p2.Z)
	return dx*dx + dy*dy + dz*dz
}

func sortedPairs(points []Point) []Pair {
	var pairs []Pair
	for i := range points {
		for j := i + 1; j < len(points); j++ {
			pairs = append(pairs, Pair{A: i, B: j, DistSq: squaredEuclideanDistance(points[i], points[j])})
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].DistSq < pairs[j].DistSq
	})
	return pairs
}

func largestCircuitProduct(points []Point, connectionCount int) int {
	pairs := sortedPairs(points)
	uf := unionfind.New(len(points))
	for i, pair := range pairs {
		if i >= connectionCount {
			break
		}
		if !uf.Connected(pair.A, pair.B) {
			uf.Union(pair.A, pair.B)
		}
	}

	circuitSizes := make(map[int]int)
	for i := range points {
		circuitSizes[uf.Find(i)]++
	}
	var sizes []int
	for _, size := range circuitSizes {
		sizes = append(sizes, size)
	}
	sort.Slice(sizes, func(i, j int) bool { return sizes[i] > sizes[j] })
	if len(sizes) < 3 {
		log.Fatal("less than 3 circuits found")
	}
	return sizes[0] * sizes[1] * sizes[2]
}

func solvePart1(input string) int {
	points, err := parsePoints(input)
	if err != nil {
		log.Fatal(err)
	}
	return largestCircuitProduct(points, 1000)
}

func solvePart2(input string) int {
	points, err := parsePoints(input)
	if err != nil {
		log.Fatal(err)
	}
	pairs := sortedPairs(points)
	uf := unionfind.New(len(points))
	for _, pair := range pairs {
		if !uf.Connected(pair.A, pair.B) {
			uf.Union(pair.A, pair.B)
			if uf.Count() == 1 {
				return points[pair.A].X * points[pair.B].X
			}
		}
	}
	log.Fatal("all points never connected")
	return 0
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
