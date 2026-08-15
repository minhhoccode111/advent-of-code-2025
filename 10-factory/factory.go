package main

import (
	"fmt"
	"log"
	"math/big"
	"math/bits"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("input")
	if err != nil {
		log.Fatal(err)
	}
	input := string(data)
	fmt.Println("part 1:", solve(input))
	fmt.Println("part 2:", solvePart2(input))
}

func solve(input string) int {
	total := 0
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		target, buttons := parseMachine(line)
		total += minPresses(target, buttons)
	}
	return total
}

func parseMachine(line string) (int, []int) {
	open := strings.IndexByte(line, '[')
	close := strings.IndexByte(line, ']')
	target := 0
	for i := open + 1; i < close; i++ {
		if line[i] == '#' {
			target |= 1 << uint(i-open-1)
		}
	}

	if brace := strings.IndexByte(line, '{'); brace >= 0 {
		line = line[:brace]
	}

	var buttons []int
	for {
		start := strings.IndexByte(line, '(')
		if start < 0 {
			break
		}
		end := strings.IndexByte(line[start:], ')')
		if end < 0 {
			break
		}
		end += start

		mask := 0
		for _, field := range strings.Split(line[start+1:end], ",") {
			n, err := strconv.Atoi(strings.TrimSpace(field))
			if err != nil {
				log.Fatal(err)
			}
			mask |= 1 << uint(n)
		}
		buttons = append(buttons, mask)
		line = line[end+1:]
	}
	return target, buttons
}

func minPresses(target int, buttons []int) int {
	if target == 0 {
		return 0
	}

	maxMask := target
	for _, button := range buttons {
		maxMask |= button
	}
	size := 1 << uint(bits.Len(uint(maxMask)))
	dist := make([]int, size)
	for i := range dist {
		dist[i] = -1
	}
	dist[0] = 0

	queue := make([]int, 0, size)
	queue = append(queue, 0)
	for head := 0; head < len(queue); head++ {
		state := queue[head]
		if state == target {
			return dist[state]
		}
		for _, button := range buttons {
			next := state ^ button
			if dist[next] == -1 {
				dist[next] = dist[state] + 1
				queue = append(queue, next)
			}
		}
	}
	return -1
}

func parseJoltageMachine(line string) ([]int, [][]int) {
	var buttons [][]int
	for {
		start := strings.IndexByte(line, '(')
		if start < 0 {
			break
		}
		end := strings.IndexByte(line[start:], ')')
		if end < 0 {
			break
		}
		end += start

		var button []int
		for _, field := range strings.Split(line[start+1:end], ",") {
			field = strings.TrimSpace(field)
			if field == "" {
				continue
			}
			n, err := strconv.Atoi(field)
			if err != nil {
				log.Fatal(err)
			}
			button = append(button, n)
		}
		buttons = append(buttons, button)
		line = line[end+1:]
	}

	open := strings.IndexByte(line, '{')
	close := strings.IndexByte(line, '}')
	if open < 0 || close < 0 {
		log.Fatalf("missing joltage requirements: %s", line)
	}
	var target []int
	for _, field := range strings.Split(line[open+1:close], ",") {
		n, err := strconv.Atoi(strings.TrimSpace(field))
		if err != nil {
			log.Fatal(err)
		}
		target = append(target, n)
	}
	return target, buttons
}

func solvePart2(input string) int {
	total := 0
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		target, buttons := parseJoltageMachine(line)
		total += minJoltagePresses(target, buttons)
	}
	return total
}

func minJoltagePresses(target []int, buttons [][]int) int {
	rows := len(target)
	cols := len(buttons)
	matrix := make([][]*big.Rat, rows)
	for row := 0; row < rows; row++ {
		matrix[row] = make([]*big.Rat, cols+1)
		for col := 0; col < cols; col++ {
			value := int64(0)
			for _, counter := range buttons[col] {
				if counter == row {
					value = 1
					break
				}
			}
			matrix[row][col] = new(big.Rat).SetInt64(value)
		}
		matrix[row][cols] = new(big.Rat).SetInt64(int64(target[row]))
	}

	pivots, ok := rref(matrix, rows, cols)
	if !ok {
		log.Fatal("inconsistent joltage system")
	}

	isPivot := make([]bool, cols)
	for _, col := range pivots {
		isPivot[col] = true
	}
	var free []int
	for col := 0; col < cols; col++ {
		if !isPivot[col] {
			free = append(free, col)
		}
	}

	type equation struct {
		den      int64
		constant int64
		coeffs   []int64
	}
	equations := make([]equation, len(pivots))
	for row := range pivots {
		den := int64(1)
		for _, col := range free {
			den = lcm(den, matrix[row][col].Denom().Int64())
		}
		den = lcm(den, matrix[row][cols].Denom().Int64())

		equations[row].den = den
		equations[row].constant = scaledNumerator(matrix[row][cols], den)
		equations[row].coeffs = make([]int64, len(free))
		for k, col := range free {
			equations[row].coeffs[k] = scaledNumerator(matrix[row][col], den)
		}
	}

	bounds := make([]int64, len(free))
	for k, col := range free {
		bound := int64(0)
		for i, counter := range buttons[col] {
			if target[counter] < 0 {
				log.Fatal("negative joltage")
			}
			if i == 0 || int64(target[counter]) < bound {
				bound = int64(target[counter])
			}
		}
		bounds[k] = bound
	}

	values := make([]int64, len(free))
	best := -1
	var search func(int, int64)
	search = func(index int, freeSum int64) {
		if best >= 0 && freeSum >= int64(best) {
			return
		}
		if index == len(free) {
			total := freeSum
			for row := range equations {
				numerator := equations[row].constant
				for k, value := range values {
					numerator -= equations[row].coeffs[k] * value
				}
				if numerator%equations[row].den != 0 {
					return
				}
				presses := numerator / equations[row].den
				if presses < 0 {
					return
				}
				total += presses
			}
			if best < 0 || total < int64(best) {
				best = int(total)
			}
			return
		}
		for value := int64(0); value <= bounds[index]; value++ {
			values[index] = value
			search(index+1, freeSum+value)
		}
	}
	search(0, 0)

	if best < 0 {
		log.Fatal("no nonnegative joltage solution")
	}
	return best
}

func rref(matrix [][]*big.Rat, rows, cols int) ([]int, bool) {
	pivotRow := 0
	var pivots []int
	for col := 0; col < cols && pivotRow < rows; col++ {
		pivot := -1
		for row := pivotRow; row < rows; row++ {
			if matrix[row][col].Sign() != 0 {
				pivot = row
				break
			}
		}
		if pivot < 0 {
			continue
		}

		matrix[pivotRow], matrix[pivot] = matrix[pivot], matrix[pivotRow]
		pivotValue := new(big.Rat).Set(matrix[pivotRow][col])
		for c := col; c <= cols; c++ {
			matrix[pivotRow][c] = new(big.Rat).Quo(matrix[pivotRow][c], pivotValue)
		}

		for row := 0; row < rows; row++ {
			if row == pivotRow || matrix[row][col].Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Set(matrix[row][col])
			for c := col; c <= cols; c++ {
				term := new(big.Rat).Mul(factor, matrix[pivotRow][c])
				matrix[row][c] = new(big.Rat).Sub(matrix[row][c], term)
			}
		}

		pivots = append(pivots, col)
		pivotRow++
	}

	for row := pivotRow; row < rows; row++ {
		if matrix[row][cols].Sign() != 0 {
			return nil, false
		}
	}
	return pivots, true
}

func scaledNumerator(value *big.Rat, denominator int64) int64 {
	var numerator big.Int
	numerator.Mul(value.Num(), big.NewInt(denominator))
	numerator.Quo(&numerator, value.Denom())
	return numerator.Int64()
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func lcm(a, b int64) int64 {
	if a == 0 || b == 0 {
		return 0
	}
	return a / gcd(a, b) * b
}
