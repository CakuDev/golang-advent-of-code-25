package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

const SIZE int = 1000

func main() {
	fmt.Println("Starting proccess at", time.Now().Format("15:04:05.000"))
	// Get file data
	b, err := os.ReadFile("input.txt")
	check(err)
	lines := strings.Split(string(b), "\r\n")
	res := getSizesMultPart1(lines)
	fmt.Println("\tPART1: The solution is", res)
	fmt.Println("Part 1 finished and part 2 started at", time.Now().Format("15:04:05.000"))
	res = getSizesMultPart2(lines)
	fmt.Println("\tPART2: The solution is", res)
	fmt.Println("Part 2 finished at", time.Now().Format("15:04:05.000"))
}

func check(err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func getSizesMultPart1(lines []string) int {
	boxes := getBoxes(lines)
	distances := make([]Distance, 0, SIZE)
	// Calculating distances of all boxes
	for i, b := range boxes {
		for j := i + 1; j < len(boxes); j++ {
			d := b.distance(*boxes[j])
			if len(distances) < SIZE || d < distances[SIZE-1].length {
				distances = addDistance(distances, Distance{b, boxes[j], d})
			}
		}
	}
	circuits := []*Circuit{}
	// Connect all boxes following distances array
	for _, d := range distances {
		b1 := d.b1
		b2 := d.b2
		if b1.circuit == nil && b2.circuit == nil {
			c := Circuit{[]*Box{b1, b2}}
			circuits = append(circuits, &c)
			b1.circuit = &c
			b2.circuit = &c
		} else if b1.circuit != nil && b2.circuit == nil {
			c := b1.circuit
			b2.circuit = c
			c.boxes = append(c.boxes, b2)
		} else if b1.circuit == nil && b2.circuit != nil {
			b1.circuit = b2.circuit
			b2.circuit.boxes = append(b2.circuit.boxes, b1)
		} else if b1.circuit != b2.circuit {
			oldC := b2.circuit
			for _, b := range b2.circuit.boxes {
				b.circuit = b1.circuit
				b1.circuit.boxes = append(b1.circuit.boxes, b)
			}
			// Remove the circuit that have been binded with the first one
			oldI := -1
			for i, c := range circuits {
				if oldC == c {
					oldI = i
					break
				}
			}
			if oldI >= 0 {
				circuits = slices.Concat(circuits[:oldI], circuits[oldI+1:])
			}
		}
	}
	// Get the 3 biggest circuits
	maxCircuits := []Circuit{}
	for _, c := range circuits {
		if len(maxCircuits) < 3 {
			maxCircuits = append(maxCircuits, *c)
			continue
		}
		for i, mc := range maxCircuits {
			if len(c.boxes) > len(mc.boxes) {
				maxCircuits[i] = *c
				c = &mc
			}
		}
	}
	total := 1
	for _, c := range maxCircuits {
		total *= len(c.boxes)
	}
	return total
}

func getSizesMultPart2(lines []string) int {
	boxes := getBoxes(lines)
	distances := []Distance{}
	// Calculating distances of all boxes
	for i, b := range boxes {
		for j := i + 1; j < len(boxes); j++ {
			d := b.distance(*boxes[j])
			distances = addDistancePart2(distances, Distance{b, boxes[j], d})
		}
	}
	circuits := []*Circuit{}
	x1 := 0
	x2 := 0
	// Connect boxes following distances order until all of them are connected
	for _, d := range distances {
		b1 := d.b1
		b2 := d.b2
		x1 = b1.x
		x2 = b2.x
		if b1.circuit == nil && b2.circuit == nil {
			c := Circuit{[]*Box{b1, b2}}
			circuits = append(circuits, &c)
			b1.circuit = &c
			b2.circuit = &c
		} else if b1.circuit != nil && b2.circuit == nil {
			c := b1.circuit
			b2.circuit = c
			c.boxes = append(c.boxes, b2)
		} else if b1.circuit == nil && b2.circuit != nil {
			b1.circuit = b2.circuit
			b2.circuit.boxes = append(b2.circuit.boxes, b1)
		} else if b1.circuit != b2.circuit {
			oldC := b2.circuit
			for _, b := range b2.circuit.boxes {
				b.circuit = b1.circuit
				b1.circuit.boxes = append(b1.circuit.boxes, b)
			}
			// Remove the circuit that have been binded with the first one
			oldI := -1
			for i, c := range circuits {
				if oldC == c {
					oldI = i
					break
				}
			}
			if oldI >= 0 {
				circuits = slices.Concat(circuits[:oldI], circuits[oldI+1:])
			}
		}
		if len(circuits) == 1 && len(circuits[0].boxes) == len(lines) {
			break
		}
	}
	return x1 * x2
}

func getBoxes(lines []string) []*Box {
	boxes := make([]*Box, 0, len(lines))
	for _, l := range lines {
		ls := strings.Split(l, ",")
		x, err := strconv.Atoi(ls[0])
		check(err)
		y, err := strconv.Atoi(ls[1])
		check(err)
		z, err := strconv.Atoi(ls[2])
		check(err)
		boxes = append(boxes, &Box{x, y, z, nil})
	}
	return boxes
}

func addDistance(distances []Distance, distance Distance) []Distance {
	for i, d := range distances {
		if distance.length < d.length {
			distances[i] = distance
			distance = d
		}
	}
	if len(distances) < SIZE {
		distances = append(distances, distance)
	}
	return distances
}

func addDistancePart2(distances []Distance, distance Distance) []Distance {
	for i, d := range distances {
		if distance.length < d.length {
			distances[i] = distance
			distance = d
		}
	}
	distances = append(distances, distance)
	return distances
}

/************************
******* TYPES ***********
*************************/

type Distance struct {
	b1     *Box
	b2     *Box
	length float64
}

type Circuit struct {
	boxes []*Box
}

type Box struct {
	x       int
	y       int
	z       int
	circuit *Circuit
}

func (b Box) distance(b1 Box) float64 {
	// Euclidean distance
	return math.Sqrt(math.Pow(float64(b.x-b1.x), 2) + math.Pow(float64(b.y-b1.y), 2) + math.Pow(float64(b.z-b1.z), 2))
}
