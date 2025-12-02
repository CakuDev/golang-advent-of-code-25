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
	current_position := 50
	for _, line := range lines {
		// Get direction and amount from line
		rotation := getRotationValue(line)
		current_position += rotation

		// Check for out of bound (0-99)
		current_position = current_position % 100
		if current_position < 0 {
			current_position = 100 + current_position
		}

		// Increase password counter when position is equals to 0
		if current_position == 0 {
			password += 1
		}
	}

	return password
}

func getPart2Password(lines []string) int {
	password := 0
	current_position := 50
	for _, line := range lines {
		// Get direction and amount from line
		rotation := getRotationValue(line)
		new_position := current_position + rotation

		// Check if the dial has crossed the 0 (multiple laps possible)
		if new_position >= 100 {
			password += new_position / 100
		}
		if new_position <= 0 {
			password += (-new_position + 100) / 100
			// If the left rotation starts at 0, the first lap doesn't count
			if current_position == 0 {
				password -= 1
			}
		}
		// Check for out of bound (0-99)
		current_position = new_position
		current_position = current_position % 100
		if current_position < 0 {
			current_position = 100 + current_position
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
