package main

import (
	"bytes"
	"fmt"
	"os"
	"time"
)

func main() {
	fmt.Println("Starting proccess at", time.Now().Format("15:04:05.000"))
	// Get file data
	b, err := os.ReadFile("input.txt")
	check(err)
	lines := bytes.Split(b, []byte("\r\n"))
	lines1 := [][]byte{}
	for _, l := range lines {
		lines1 = append(lines1, bytes.Clone(l))
	}
	// Part 1
	res := getTotalSplitsPart1(lines1)
	fmt.Println("\tPART1: The beam has split", res, "times")
	fmt.Println("Part 1 finished and part 2 started at", time.Now().Format("15:04:05.000"))
	// Part 2
	res = getTotalTimelinesPart2(lines)
	fmt.Println("\tPART2: The beam ended up in", res, "timelines")
	fmt.Println("Part 2 finished at", time.Now().Format("15:04:05.000"))
}

func check(err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func getTotalSplitsPart1(lines [][]byte) int {
	sum := 0
	for i, b := range lines[0] {
		if b == 'S' {
			sum += throwBeamPart1(lines, i, 1)
		}
	}
	return sum
}

func throwBeamPart1(lines [][]byte, col int, row int) int {
	if row < 0 || row >= len(lines) || // Row limit conditions
		col < 0 || col >= len(lines[row]) || // Colum limit conditions
		lines[row][col] == '|' { // Existing beam condition
		return 0
	}
	// If it's an empty space, create beam and continue it downward
	if lines[row][col] == '.' {
		lines[row][col] = '|'
		return throwBeamPart1(lines, col, row+1)
	}
	// If it's a splitter, split the beam to both sides and add one to total splits
	if lines[row][col] == '^' {
		return 1 + throwBeamPart1(lines, col-1, row) + throwBeamPart1(lines, col+1, row)
	}
	return 0
}

func getTotalTimelinesPart2(lines [][]byte) int {
	sums := map[Coord]int{}
	for i, bs := range lines {
		newSums := map[Coord]int{}
		for j, b := range bs {
			switch b {
			case 'S': // Set 1 timeline to current coord
				newSums[Coord{j, i}] = 1
			case '.': // Copy the total timelines of the upward coord to the current coord
				newSums[Coord{j, i}] = newSums[Coord{j, i}] + sums[Coord{j, i - 1}]
			case '^': // Copy the total timelines of the upward coord to the left and right coords
				newSums[Coord{j - 1, i}] = newSums[Coord{j - 1, i}] + sums[Coord{j, i - 1}]
				newSums[Coord{j + 1, i}] = newSums[Coord{j + 1, i}] + sums[Coord{j, i - 1}]
			}
		}
		sums = newSums
	}
	sum := 0
	for _, v := range sums {
		sum += v
	}
	return sum
}

/************************
******* TYPES ***********
*************************/

type Coord struct {
	x int
	y int
}
