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

	// Get all file lines (commands) and calculate passwords
	lines := strings.Split(string(data), "\r\n")
	password1 := getPart1Password(lines)
	fmt.Println("PART 1: The password is", password1)
	password2 := getPart2Password(lines)
	fmt.Println("PART 2: The password is", password2)
}

func check(err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func getPart1Password(lines []string) int {
	password := 0
	currentPosition := 50
	for _, line := range lines {
		// Get direction and amount from line
		rotation := getRotationValue(line)
		currentPosition += rotation

		// Check for out of bound (0-99)
		currentPosition = currentPosition % 100
		if currentPosition < 0 {
			currentPosition = 100 + currentPosition
		}

		// Increase password counter when position is equals to 0
		if currentPosition == 0 {
			password += 1
		}
	}

	return password
}

func getPart2Password(lines []string) int {
	password := 0
	currentPosition := 50
	for _, line := range lines {
		// Get direction and amount from line
		rotation := getRotationValue(line)
		newPosition := currentPosition + rotation

		// Check if the dial has crossed the 0 (multiple laps possible)
		if newPosition >= 100 {
			password += newPosition / 100
		}
		if newPosition <= 0 {
			password += (-newPosition + 100) / 100
			// If the left rotation starts at 0, the first lap doesn't count
			if currentPosition == 0 {
				password -= 1
			}
		}
		// Check for out of bound (0-99)
		currentPosition = newPosition
		currentPosition = currentPosition % 100
		if currentPosition < 0 {
			currentPosition = 100 + currentPosition
		}
	}

	return password
}

func getRotationValue(line string) int {
	direction := line[0]
	rotation, err := strconv.Atoi(line[1:])
	check(err)

	// Add or substract according to the rotation direction
	if direction == 'L' {
		rotation = -rotation
	}
	return rotation
}
