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
	res := getFitRegionsPart1(lines)
	fmt.Println("\tPART1: The solution is", res)
	fmt.Println("Part 1 finished and part 2 started at", time.Now().Format("15:04:05.000"))
	// res = getAllPathPart2(lines)
	// fmt.Println("\tPART2: The solution is", res)
	// fmt.Println("Part 2 finished at", time.Now().Format("15:04:05.000"))
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func getFitRegionsPart1(lines []string) int {
	shapes, regions := parseShapesAndRegions(lines)
	fitRegions := 0
	for _, region := range regions {
		size := region.width * region.length
		spaceNeeded := 0
		for i, shape := range region.shapes {
			spaceNeeded += shapes[i] * shape
		}
		if spaceNeeded < size {
			fitRegions++
		}
	}
	return fitRegions
}

func parseShapesAndRegions(lines []string) ([]int, []Region) {
	shapes := []int{}
	regions := []Region{}
	var shape int
	for _, l := range lines {
		// Shape or region
		if strings.Contains(l, ":") {
			ls := strings.Fields(l)
			// Region line -> 4x4: 0 0 1 0
			if len(ls) > 1 {
				regions = append(regions, parseRegion(ls))
			}

		} else if len(l) > 0 {
			// Shape line
			shape += strings.Count(l, "#")
		} else {
			shapes = append(shapes, shape)
			shape = 0
		}
	}
	return shapes, regions
}

func parseRegion(ls []string) Region {
	// Dimensions format -> 4x4:
	dimensions := strings.Split(strings.TrimSuffix(ls[0], ":"), "x")
	width, err := strconv.Atoi(dimensions[0])
	check(err)
	length, err := strconv.Atoi(dimensions[1])
	check(err)
	shapes := []int{}
	for _, s := range ls[1:] {
		i, err := strconv.Atoi(s)
		check(err)
		shapes = append(shapes, i)
	}
	return Region{width, length, shapes}
}

type Region struct {
	width  int
	length int
	shapes []int
}
