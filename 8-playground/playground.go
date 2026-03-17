package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"

	unionfind "playground/union-find"
)

// a point in 3D space
type Point struct {
	X, Y, Z int
}

// a pair of points and it's distance
type Pair struct {
	// indexes of the points
	A, B   int
	DistSq float64
}

func main() {
	// read all points from input file
	points, err := readInput("input")
	if err != nil {
		log.Fatal(err)
	}

	// create a slice of pairs
	var pairs []Pair
	// for each point
	for i := range points {
		// create a pair between it and every other point
		for j := i + 1; j < len(points); j++ {
			// calculate it's 3D distance
			distSq := squaredEuclideanDistance(points[i], points[j])
			// append to the pairs slice
			pairs = append(pairs, Pair{A: i, B: j, DistSq: distSq})
		}
	}

	// sort the pairs slice by distance ascending
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].DistSq < pairs[j].DistSq
	})

	// create a new unionfind data structure for 1000 points
	uf := unionfind.New(len(points))
	// connect only the 1000 closest pairs
	for i, pair := range pairs {
		if i >= 1000 {
			break
		}
		// connect if not connected
		if !uf.Connected(pair.A, pair.B) {
			uf.Union(pair.A, pair.B)
		}
	}

	// count the size (rank) of each root
	circuitSizes := make(map[int]int)
	for i := range points {
		root := uf.Find(i)
		circuitSizes[root]++
	}

	// extract circuit sizes (rank) to a slice
	var sizes []int
	for _, size := range circuitSizes {
		sizes = append(sizes, size)
	}

	// sort to get the 3 largest
	sort.Slice(sizes, func(i, j int) bool {
		return sizes[i] > sizes[j]
	})

	if len(sizes) < 3 {
		log.Fatal("Less than 3 circuits found")
	}

	// multiply the 3 largest and print the result
	result := sizes[0] * sizes[1] * sizes[2]
	fmt.Println(result)
}

func readInput(filename string) ([]Point, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var points []Point
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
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

	return points, scanner.Err()
}

func squaredEuclideanDistance(p1, p2 Point) float64 {
	dx := float64(p1.X - p2.X)
	dy := float64(p1.Y - p2.Y)
	dz := float64(p1.Z - p2.Z)
	return dx*dx + dy*dy + dz*dz
}
