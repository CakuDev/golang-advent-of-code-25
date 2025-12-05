package main

import (
	"fmt"
	"os"
	"slices"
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

	// Part 1
	res := getFreshIngredientsPart1(lines)
	fmt.Println("\tPART1: There are", res, "fresh ingredients")

	fmt.Println("Part 1 finished and part 2 started at", time.Now().Format("15:04:05.000"))

	// Part 2
	res = getTotalValidIdsPart2(lines)
	fmt.Println("\tPART2: There are", res, "total valid ids")
	fmt.Println("Part 2 finished at", time.Now().Format("15:04:05.000"))
}

func check(err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func getFreshIngredientsPart1(lines []string) int {
	sum := 0
	validRanges := []Range{}
	rangeSection := true
	for _, line := range lines {
		// Empty line is the separation between ranges and ids in the file
		if line == "" {
			rangeSection = false
			continue
		}
		if rangeSection {
			validRanges = append(validRanges, ParseRange(line))
		} else {
			isValid(validRanges, line)
		}
	}
	return sum
}

func isValid(validRanges []Range, line string) bool {
	id, err := strconv.Atoi(line)
	check(err)
	for _, r := range validRanges {
		if r.Contains(id) {
			return true
		}
	}
	return false
}

func getTotalValidIdsPart2(lines []string) int {
	validRanges := []Range{}
	for _, line := range lines {
		if line == "" {
			break
		}
		addRange(&validRanges, ParseRange(line))
	}
	sum := 0
	for _, r := range validRanges {
		sum += r.max - r.min + 1 // Because min and max are inclusive {3 5} -> 5-3+1=3
	}
	return sum
}

func addRange(rr *[]Range, r Range) {
	if len(*rr) == 0 {
		*rr = append(*rr, r)
		return
	}
	// Binary search the sorted position by min values of ranges
	left := 0
	right := len(*rr)
	for {
		if left == right {
			*rr = slices.Insert(*rr, left, r)
			mergeRanges(rr, left)
			break
		}
		i := (left + right) / 2
		isCorrectPlace := i > 0 && (*rr)[i-1].min < r.min && // Previous range condition
			i < len(*rr) && (*rr)[i].min >= r.min // Next range condition
		if isCorrectPlace {
			*rr = slices.Insert(*rr, i, r)
			mergeRanges(rr, i)
			break
		} else {
			left, right = getNewBoundaries(rr, r, left, right, i)
		}
	}
}

func getNewBoundaries(rr *[]Range, r Range, left int, right int, i int) (int, int) {
	if i < len(*rr) && (*rr)[i].min < r.min {
		// Move indexes right
		if left == right-1 {
			left = right
		} else {
			left = i
		}
	} else {
		// Move indexes left
		if right == left+1 {
			right = left
		} else {
			right = i
		}
	}
	return left, right
}

func mergeRanges(rr *[]Range, i int) {
	// Merge left side
	curr := i
	for {
		//  Max of previous range and min of current range don't collide: [{3 5} <- {6 7}]
		if curr == 0 || (*rr)[curr-1].max < (*rr)[curr].min {
			break
		} else {
			minValue := min((*rr)[curr-1].min, (*rr)[curr].min)
			maxValue := max((*rr)[curr-1].max, (*rr)[curr].max)
			*rr = slices.Concat((*rr)[:curr-1], []Range{{minValue, maxValue}}, (*rr)[curr+1:])
			curr--
		}
	}
	// Merge right side
	for {
		//  Max of current range and min of next range don't collide: [{3 5} -> {6 7}]
		if curr == len(*rr)-1 || (*rr)[curr].max < (*rr)[curr+1].min {
			break
		} else {
			minValue := min((*rr)[curr].min, (*rr)[curr+1].min)
			maxValue := max((*rr)[curr].max, (*rr)[curr+1].max)
			*rr = slices.Concat((*rr)[:curr], []Range{{minValue, maxValue}}, (*rr)[curr+2:])
		}
	}
}

/************************
******* TYPES ***********
*************************/

type Range struct {
	min int
	max int
}

func ParseRange(str string) Range {
	// str format: 123-456
	spl := strings.Split(str, "-")
	min, err := strconv.Atoi(spl[0])
	check(err)
	max, err := strconv.Atoi(spl[1])
	check(err)
	return Range{min, max}
}

func (r Range) Contains(n int) bool {
	return r.min <= n && r.max >= n
}
