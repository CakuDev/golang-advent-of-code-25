package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	fmt.Println("Starting proccess at", time.Now().Format("15:04:05.000"))
	// Get file data
	b, err := os.ReadFile("input.txt")
	check(err)
	lines := strings.Split(string(b), "\r\n")
	res := getMaxAreaPart1(lines)
	fmt.Println("\tPART1: The solution is", res)
	fmt.Println("Part 1 finished and part 2 started at", time.Now().Format("15:04:05.000"))
	res = getMaxAreaPart2(lines)
	fmt.Println("\tPART2: The solution is", res)
	fmt.Println("Part 2 finished at", time.Now().Format("15:04:05.000"))
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func getMaxAreaPart1(lines []string) int {
	// Parse lines
	tiles := []Vector2{}
	for _, l := range lines {
		ls := strings.Split(l, ",")
		x, err := strconv.Atoi(ls[0])
		check(err)
		y, err := strconv.Atoi(ls[1])
		check(err)
		tiles = append(tiles, Vector2{x, y})
	}
	// Get max area
	max := 0
	for i, t1 := range tiles {
		for j := i + 1; j < len(tiles); j++ {
			t2 := tiles[j]
			a := getArea(t1, t2)
			if a > max {
				max = a
			}
		}
	}
	return max
}

func getMaxAreaPart2(lines []string) int {
	// Parse lines
	tiles := []Vector2{}
	for _, l := range lines {
		ls := strings.Split(l, ",")
		x, err := strconv.Atoi(ls[0])
		check(err)
		y, err := strconv.Atoi(ls[1])
		check(err)
		tiles = append(tiles, Vector2{x, y})
	}
	// Get max area
	max := 0
	for i, t1 := range tiles {
		for j := i + 1; j < len(tiles); j++ {
			t2 := tiles[j]
			if !isInsideArea(i, j, tiles) {
				continue
			}
			a := getArea(t1, t2)
			if a > max {
				max = a
			}
		}
	}
	return max
}

func getArea(v1 Vector2, v2 Vector2) int {
	var b int
	if v1.x >= v2.x {
		b = v1.x - v2.x + 1
	} else {
		b = v2.x - v1.x + 1
	}
	var h int
	if v1.y >= v2.y {
		h = v1.y - v2.y + 1
	} else {
		h = v2.y - v1.y + 1
	}
	return b * h
}

func isInsideArea(i1 int, i2 int, tiles []Vector2) bool {
	t1 := tiles[i1]
	t2 := tiles[i2]
	xmin := min(t1.x, t2.x)
	xmax := max(t1.x, t2.x)
	ymin := min(t1.y, t2.y)
	ymax := max(t1.y, t2.y)
	// Check if any line intersects with the rect
	isOutside := true
	for i, tl1 := range tiles {
		// Last tile is connected with the first one
		tl2 := tiles[(i+1)%len(tiles)]
		if tl1.x == tl2.x { // Vertical line
			isOutside = xmax > tl1.x && tl1.x > xmin && // Line is between the rect
				!(tl1.y <= ymin && tl2.y <= ymin) && // The line is not completely in the leftside of the rect
				!(tl1.y >= ymax && tl2.y >= ymax) // The line is not completely in the rightside of the rect
		} else { // Horizontal line
			isOutside = ymax > tl1.y && tl1.y > ymin && // Line is between the rect
				!(tl1.x <= xmin && tl2.x <= xmin) && // The line is not completely under the rect
				!(tl1.x >= xmax && tl2.x >= xmax) // The line is not completely above the rect
		}
		if isOutside {
			break
		}
	}
	return !isOutside
}

/************************
******* TYPES ***********
*************************/

type Vector2 struct {
	x int
	y int
}
