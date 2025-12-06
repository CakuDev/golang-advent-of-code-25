package main

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	fmt.Println("Starting proccess at", time.Now().Format("15:04:05.000"))
	// Get file data
	b, err := os.ReadFile("input.txt")
	check(err)
	lines := bytes.Split(b, []byte("\r\n"))
	// Part 1
	res := sumAllPart1(lines)
	fmt.Println("\tPART1: Total sum is", res)
	fmt.Println("Part 1 finished and part 2 started at", time.Now().Format("15:04:05.000"))
	// Part 2
	res = sumAllPart2(lines)
	fmt.Println("\tPART2: Total sum is", res)
	fmt.Println("Part 2 finished at", time.Now().Format("15:04:05.000"))
}

func check(err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func sumAllPart1(b [][]byte) int {
	sum := 0
	nums := initSums(len(b))
	var op byte
	// len(b[0]) because all lines have same length
	for i := range len(b[0]) {
		// Problems are separated by a column of whitespaces
		allWhiteSpace := proccessColumn(b, i, &nums, &op)
		if !allWhiteSpace {
			continue
		}
		sum += getProblemSolution(nums, op)
		nums = initSums(len(b))
	}
	// Solve last problem in file
	sum += getProblemSolution(nums, op)
	return sum
}

func sumAllPart2(b [][]byte) int {
	sum := 0
	nums := [][]byte{}
	var op byte
	// len(b[0]) because all lines have same length
	for i := range len(b[0]) {
		// The numbers are written in column, not in row
		columnNum := initSums(len(b))
		allWhiteSpace := proccessColumn(b, i, &columnNum, &op)
		// Problems are separated by a column of whitespaces
		if !allWhiteSpace {
			bn := bytes.Join(columnNum, []byte{})
			nums = append(nums, bn)
			continue
		}
		sum += getProblemSolution(nums, op)
		nums = [][]byte{}
	}
	// Solve last problem in file
	sum += getProblemSolution(nums, op)
	return sum
}

func proccessColumn(b [][]byte, i int, nums *[][]byte, op *byte) (allWhiteSpace bool) {
	allWhiteSpace = true
	for j := range len(b) {
		if b[j][i] == ' ' {
			continue
		} else {
			allWhiteSpace = false
		}
		if j == len(b)-1 {
			*op = b[j][i]
		} else {
			(*nums)[j] = append((*nums)[j], b[j][i])
		}
	}
	return allWhiteSpace
}

func getProblemSolution(nums [][]byte, op byte) int {
	var ssum int
	if op == '+' {
		ssum = 0
	} else {
		ssum = 1
	}
	for _, bn := range nums {
		n, err := strconv.Atoi(string(bn))
		check(err)
		if op == '+' {
			ssum += n
		} else {
			ssum *= n
		}
	}
	return ssum
}

func initSums(h int) [][]byte {
	a := [][]byte{}
	// -1 because last line is not a number, it's the operator
	for range h - 1 {
		a = append(a, []byte{})
	}
	return a
}
