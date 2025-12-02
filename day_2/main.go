package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// Read input file
	data, err := os.ReadFile("input.txt")
	check(err)
	ranges := strings.Split(string(data), ",")
	sum := getPart1SumInvalidIds(ranges)
	fmt.Println("PART 1: The total sum of invalid ids is", sum)
	sum = getPart2SumInvalidIds(ranges)
	fmt.Println("PART 2: The total sum of invalid ids is", sum)
}

func check(err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func getPart1SumInvalidIds(ranges []string) int {
	sum := 0
	for _, idRange := range ranges {
		// Get range boundary integers
		rangeSplit := strings.Split(idRange, "-")
		firstValue, err := strconv.Atoi(rangeSplit[0])
		check(err)
		lastValue, err := strconv.Atoi(rangeSplit[1])
		check(err)

		for id := firstValue; id <= lastValue; id++ {
			// If the number of digits of the id is odd, it can't be a duplicated number
			strId := strconv.Itoa(id)
			idLength := len(strId)
			if idLength%2 == 1 {
				continue
			}

			// If first and second half of the number, add it to sum
			if strId[:idLength/2] == strId[idLength/2:] {
				sum += id
			}
		}
	}
	return sum
}

func getPart2SumInvalidIds(ranges []string) int {
	sum := 0
	for _, idRange := range ranges {
		// Get range boundary integers
		rangeSplit := strings.Split(idRange, "-")
		firstValue, err := strconv.Atoi(rangeSplit[0])
		check(err)
		lastValue, err := strconv.Atoi(rangeSplit[1])
		check(err)

		for id := firstValue; id <= lastValue; id++ {
			strId := strconv.Itoa(id)

			// Check all possible sequences
			if isInvalidIdPart2(strId) {
				sum += id
			}
		}
	}
	return sum
}

func isInvalidIdPart2(id string) bool {
	// The size of the repeated digit have to be <= len/2.
	for size := 1; size <= len(id)/2; size++ {
		// If the length of the id is not divisible by size, it can't be a repeatable digit
		if len(id)%size != 0 {
			continue
		}

		// Check if all digits size are equal
		digit := id[:size]
		isInvalid := true
		for i := size; i <= len(id)-size; i += size {
			if digit != id[i:i+size] {
				isInvalid = false
				break
			}
		}
		if isInvalid {
			return true
		}
	}

	// If no repeatable digit is found, is not invalid
	return false
}
