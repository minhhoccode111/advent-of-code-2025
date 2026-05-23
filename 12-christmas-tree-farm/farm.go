package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

type point struct {
	x, y int
}

type shape struct {
	area         int
	orientations [][]point
}

type region struct {
	width, height int
	counts        []int
}

func main() {
	data, err := os.ReadFile("input")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(solve(string(data)))
}

func solve(input string) int {
	shapes, regions := parse(input)
	total := 0
	for _, r := range regions {
		if regionFits(r, shapes) {
			total++
		}
	}
	return total
}

func parse(input string) ([]shape, []region) {
	blocks := strings.Split(strings.TrimSpace(input), "\n\n")
	var shapes []shape
	var regions []region
	for _, block := range blocks {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		lines := strings.Split(block, "\n")
		if strings.HasSuffix(strings.TrimSpace(lines[0]), ":") {
			var cells []point
			for y, line := range lines[1:] {
				line = strings.TrimSpace(line)
				for x := 0; x < len(line); x++ {
					if line[x] == '#' {
						cells = append(cells, point{x: x, y: y})
					}
				}
			}
			shapes = append(shapes, shape{
				area:         len(cells),
				orientations: makeOrientations(cells),
			})
			continue
		}

		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			r, ok := parseRegion(line)
			if ok {
				regions = append(regions, r)
			}
		}
	}
	return shapes, regions
}

func parseRegion(line string) (region, bool) {
	sizeText, countText, ok := strings.Cut(line, ":")
	if !ok {
		return region{}, false
	}
	widthText, heightText, ok := strings.Cut(strings.TrimSpace(sizeText), "x")
	if !ok {
		return region{}, false
	}
	width, err := strconv.Atoi(strings.TrimSpace(widthText))
	if err != nil {
		return region{}, false
	}
	height, err := strconv.Atoi(strings.TrimSpace(heightText))
	if err != nil {
		return region{}, false
	}

	var counts []int
	for _, field := range strings.Fields(countText) {
		count, err := strconv.Atoi(field)
		if err != nil {
			return region{}, false
		}
		counts = append(counts, count)
	}
	return region{width: width, height: height, counts: counts}, true
}

func makeOrientations(cells []point) [][]point {
	seen := make(map[string]bool)
	var result [][]point
	current := cells
	for turn := 0; turn < 4; turn++ {
		for _, flip := range []bool{false, true} {
			transformed := make([]point, len(current))
			for i, p := range current {
				x := p.x
				if flip {
					x = -x
				}
				transformed[i] = point{x: x, y: p.y}
			}
			normalized := normalize(transformed)
			key := pointsKey(normalized)
			if !seen[key] {
				seen[key] = true
				result = append(result, normalized)
			}
		}

		rotated := make([]point, len(current))
		for i, p := range current {
			rotated[i] = point{x: p.y, y: -p.x}
		}
		current = rotated
	}
	return result
}

func normalize(cells []point) []point {
	minX, minY := cells[0].x, cells[0].y
	for _, p := range cells {
		if p.x < minX {
			minX = p.x
		}
		if p.y < minY {
			minY = p.y
		}
	}

	out := make([]point, len(cells))
	for i, p := range cells {
		out[i] = point{x: p.x - minX, y: p.y - minY}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].y != out[j].y {
			return out[i].y < out[j].y
		}
		return out[i].x < out[j].x
	})
	return out
}

func pointsKey(cells []point) string {
	var b strings.Builder
	for _, p := range cells {
		b.WriteString(strconv.Itoa(p.x))
		b.WriteByte(',')
		b.WriteString(strconv.Itoa(p.y))
		b.WriteByte(';')
	}
	return b.String()
}

func regionFits(r region, shapes []shape) bool {
	needed, pieces := 0, 0
	for i, count := range r.counts {
		if i >= len(shapes) {
			continue
		}
		needed += count * shapes[i].area
		pieces += count
	}
	if needed > r.width*r.height {
		return false
	}
	if pieces == 0 {
		return true
	}

	block := blockSize(shapes)
	if block > 0 && pieces <= (r.width/block)*(r.height/block) {
		return true
	}

	pieceShapes := make([]int, 0, pieces)
	for i, count := range r.counts {
		for j := 0; j < count; j++ {
			pieceShapes = append(pieceShapes, i)
		}
	}
	return packable(r.width, r.height, pieceShapes, shapes)
}

func blockSize(shapes []shape) int {
	block := 0
	for _, s := range shapes {
		for _, orientation := range s.orientations {
			for _, p := range orientation {
				block = max(block, p.x+1, p.y+1)
			}
		}
	}
	return block
}

func packable(width, height int, pieces []int, shapes []shape) bool {
	sort.Slice(pieces, func(i, j int) bool {
		areaI, areaJ := shapes[pieces[i]].area, shapes[pieces[j]].area
		if areaI != areaJ {
			return areaI > areaJ
		}
		return len(shapes[pieces[i]].orientations) < len(shapes[pieces[j]].orientations)
	})

	candidates := make([][][]uint64, len(pieces))
	for i, index := range pieces {
		candidates[i] = makePlacements(shapes[index], width, height)
	}

	board := make([]uint64, height)
	var search func(int) bool
	search = func(piece int) bool {
		if piece == len(pieces) {
			return true
		}
		for _, placement := range candidates[piece] {
			overlap := false
			for y, mask := range placement {
				if mask != 0 && board[y]&mask != 0 {
					overlap = true
					break
				}
			}
			if overlap {
				continue
			}

			for y, mask := range placement {
				board[y] |= mask
			}
			if search(piece + 1) {
				return true
			}
			for y, mask := range placement {
				board[y] &^= mask
			}
		}
		return false
	}
	return search(0)
}

func makePlacements(s shape, width, height int) [][]uint64 {
	var result [][]uint64
	for _, orientation := range s.orientations {
		pieceWidth, pieceHeight := 0, 0
		for _, p := range orientation {
			pieceWidth = max(pieceWidth, p.x+1)
			pieceHeight = max(pieceHeight, p.y+1)
		}
		if pieceWidth > width || pieceHeight > height {
			continue
		}

		for y := 0; y+pieceHeight <= height; y++ {
			for x := 0; x+pieceWidth <= width; x++ {
				placement := make([]uint64, height)
				for _, p := range orientation {
					placement[y+p.y] |= 1 << uint(x+p.x)
				}
				result = append(result, placement)
			}
		}
	}
	return result
}
