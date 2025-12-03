package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	// Read input file
	data, err := os.ReadFile("input.txt")
	check(err)
	banks := strings.Split(string(data), "\r\n")
	sum := getTotalJoltagePart1(banks)
	fmt.Println("PART 1: The total sum of joltage is", sum)
	sum = getTotalJoltagePart2(banks)
	fmt.Println("PART 2: The total sum of joltage is", sum)
}

func check(err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func getTotalJoltagePart1(banks []string) int {
	sum := 0
	for _, bank := range banks {
		leftDigit := 0
		rightDigit := 0
		for _, strDigit := range bank {
			digit, err := strconv.Atoi(string(strDigit))
			check(err)
			// Set higher number as the left digit
			if rightDigit > leftDigit {
				leftDigit = rightDigit
				rightDigit = 0
			}

			// If current digit is higher than rightDigit, set it as the new rightDigit
			if digit > rightDigit {
				rightDigit = digit
			}
		}
		sum += leftDigit*10 + rightDigit
	}
	return sum
}

func getTotalJoltagePart2(banks []string) int {
	sum := 0
	for _, bank := range banks {
		var joltage Joltage = Joltage([]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0})
		for i, strDigit := range bank {
			digit, err := strconv.Atoi(string(strDigit))
			check(err)
			// Set bigger number as the left digit
			joltage.orderDigits(12 - len(bank) + i)

			// If current digit is bigger than rightDigit, set it as the new rightDigit
			joltage.tryAddValue(digit)
		}
		sum += joltage.sum()
	}
	return sum
}

type Joltage []int

func (j Joltage) orderDigits(limit int) {
	// Check invalid limits
	if limit <= 1 {
		limit = 1
	}
	// Avoid moving numbers beyond the limit
	for i := len(j) - 1; i >= limit; i-- {
		// Move numbers to the left if they are bigger
		if j[i] > j[i-1] {
			j[i-1] = j[i]
			j[i] = 0
		}
	}
}

func (j Joltage) tryAddValue(n int) {
	lastIndex := len(j) - 1
	if n > j[lastIndex] {
		j[lastIndex] = n
	}
}

func (j Joltage) sum() int {
	sum := 0
	for i := range j {
		sum += j[i] * int(math.Pow10(len(j)-1-i))
	}
	return sum
}
