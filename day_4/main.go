package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// Get file data
	b, err := os.ReadFile("input.txt")
	check(err)
	lines := strings.Split(string(b), "\r\n")
	res := findAccessibleRollsPart1(lines)
	fmt.Println("PART 1: There are", res, "accessible rolls.")
	res = findAccessibleRollsPart2(lines)
	fmt.Println("PART 2: There are", res, "accessible rolls.")
}

func check(err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func findAccessibleRollsPart1(lines []string) int {
	sum := 0
	for i, line := range lines {
		for j, square := range line {
			if square != '@' {
				continue
			}
			adjacentCoords := []Coord{
				{j - 1, i - 1}, // Top Left
				{j, i - 1},     // Top
				{j + 1, i - 1}, // Top Right
				{j - 1, i},     // Left
				{j + 1, i},     // Right
				{j - 1, i + 1}, // Down Left
				{j, i + 1},     // Down
				{j + 1, i + 1}, // Down Right
			}
			if getAdjacentRolls(adjacentCoords, lines) < 4 {
				sum++
			}
		}
	}
	return sum
}

func findAccessibleRollsPart2(lines []string) int {
	accessibleRolls := []Coord{}
	for i, line := range lines {
		for j, square := range line {
			if square != '@' {
				continue
			}
			adjacentCoords := []Coord{
				{j - 1, i - 1}, // Top Left
				{j, i - 1},     // Top
				{j + 1, i - 1}, // Top Right
				{j - 1, i},     // Left
				{j + 1, i},     // Right
				{j - 1, i + 1}, // Down Left
				{j, i + 1},     // Down
				{j + 1, i + 1}, // Down Right
			}
			if getAdjacentRolls(adjacentCoords, lines) < 4 {
				accessibleRolls = append(accessibleRolls, Coord{j, i})
			}
		}
	}
	if len(accessibleRolls) > 0 {
		removeRolls(accessibleRolls, lines)
		return len(accessibleRolls) + findAccessibleRollsPart2(lines)
	} else {
		return 0
	}
}

func getAdjacentRolls(cords []Coord, lines []string) int {
	adjacentRolls := 0
	for _, c := range cords {
		if isInside(c, lines) && isRoll(c, lines) {
			adjacentRolls++
			if adjacentRolls == 4 {
				break
			}
		}
	}
	return adjacentRolls
}

func isRoll(c Coord, lines []string) bool {
	return lines[c.y][c.x] == '@'
}

func isInside(c Coord, lines []string) bool {
	return c.y >= 0 && c.y <= len(lines)-1 && c.x >= 0 && c.x <= len(lines[c.y])-1
}

func removeRolls(c []Coord, lines []string) {
	for _, c := range c {
		b := []byte(lines[c.y])
		b[c.x] = '.'
		lines[c.y] = string(b)
	}
}

/************************
******* TYPES ***********
*************************/

type Coord struct {
	x int
	y int
}
