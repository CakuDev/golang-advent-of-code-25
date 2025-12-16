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
	res := getMinButtonsPart1(lines)
	fmt.Println("\tPART1: The solution is", res)
	fmt.Println("Part 1 finished and part 2 started at", time.Now().Format("15:04:05.000"))
	// TODO: DOESN'T WORK IN SPECIFIC LINES OF INPUT (TEST FILE COMPLETE SUCCESSFULLY)
	// res = getMinButtonsPart2(lines)
	// fmt.Println("\tPART2: The solution is", res)
	// fmt.Println("Part 2 finished at", time.Now().Format("15:04:05.000"))
}

func check(err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func getMinButtonsPart1(lines []string) int {
	sum := 0
	for _, l := range lines {
		ls := strings.Split(l, " ")
		goal := parseLights(ls[0])
		lights := make([]bool, len(goal))
		buttons := [][]int{}
		for _, bs := range ls[1 : len(ls)-1] {
			buttons = append(buttons, parseButton(bs))
		}
		sum += getMinButtonsBFSLights(NodeLight{lights, []int{}, 0}, goal, buttons)
	}
	return sum
}

func parseLights(s string) []bool {
	lights := make([]bool, len(s)-2)
	// [.##.] - Remove [] of string
	for i, r := range s[1 : len(s)-1] {
		if r == '#' {
			lights[i] = true
		}
	}
	return lights
}

func parseButton(s string) []int {
	//(3,2)
	s = s[1 : len(s)-1] // Remove parenthesis
	ss := strings.Split(s, ",")
	buttons := make([]int, len(ss))
	for i, bs := range ss {
		button, err := strconv.Atoi(bs)
		check(err)
		buttons[i] = button
	}
	return buttons
}

func getMinButtonsBFSLights(root NodeLight, goal []bool, buttons [][]int) int {
	queue := []NodeLight{}
	currNode := root
	for {
		lights := currNode.prevLights
		for _, b := range currNode.button {
			lights[b] = !lights[b]
		}
		if areLightsEqual(goal, lights) {
			return currNode.depth
		}
		for _, b := range buttons {
			queue = append(queue, NodeLight{slices.Clone(lights), b, currNode.depth + 1})
		}
		currNode = queue[0]
		queue = queue[1:]
	}
}

func areLightsEqual(l1 []bool, l2 []bool) bool {
	for i, l := range l1 {
		if l2[i] != l {
			return false

		}
	}
	return true
}

func getMinButtonsPart2(lines []string) int {
	sum := 0
	for _, l := range lines {
		fmt.Println("Processing", l)
		ls := strings.Split(l, " ")
		goal := parseJoltage(ls[len(ls)-1])
		buttons := [][]int{}
		for _, bs := range ls[1 : len(ls)-1] {
			buttons = append(buttons, parseButton(bs))
		}
		matrix, size, isAllOne := buildAugmentedMatrix(goal, buttons)
		matrix.print()
		if isAllOne {
			sum += size
			continue
		}
		for {
			rref, _ := calcRref(matrix.clone())
			isNotNegative := true
			for _, row := range rref {
				if row[len(row)-1].num < 0 {
					isNotNegative = false
					break
				}
			}
			if isNotNegative {
				sum += size
				rref.print()
				break
			}
			size++
			matrix[len(matrix)-1][len(matrix[0])-1] = Rational{size, 1}
		}

	}
	return sum
}

func parseJoltage(s string) []int {
	// {2,3,4}
	ss := strings.Split(s[1:len(s)-1], ",") // Remove brackets
	j := make([]int, len(ss))
	for i, si := range ss {
		n, err := strconv.Atoi(si)
		j[i] = n
		check(err)
	}
	return j
}

// Matrix A nxm where A[i] is the equation for buttons pressed to achieve joltage i value and A[i][j] is 1 if button j increases joltage i, 0 otherwise
// n: joltages + sum button pressings equation
// m: buttons + 1(b matrix)
func buildAugmentedMatrix(goal []int, buttons [][]int) (Matrix, int, bool) {
	matrix := make(Matrix, len(goal)+1)
	maxJoltage := 0
	isAllOne := true
	for i, g := range goal {
		vector := make(Vector, len(buttons)+1)
		isAllOne = true
		for j, button := range buttons {
			if slices.Contains(button, i) {
				vector[j] = ONE
			} else {
				vector[j] = ZERO
				isAllOne = false
			}
		}
		if isAllOne {
			return matrix, g, true
		}
		vector[len(buttons)] = Rational{g, 1}
		matrix[i] = vector
		if g > maxJoltage {
			maxJoltage = g
		}
	}
	vector := make(Vector, len(buttons)+1)
	for i := range buttons {
		vector[i] = ONE
	}
	vector[len(buttons)] = Rational{maxJoltage, 1}
	matrix[len(goal)] = vector
	return matrix, maxJoltage, false
}

func calcRref(matrix Matrix) (Matrix, []int) {
	pivotI := 0
	pivotJ := 0
	freeVars := []int{}
	for pivotI < len(matrix) && pivotJ < len(matrix[0])-1 {
		//matrix.print()
		//fmt.Println()
		// Find the indexes of rows which coefficient of col pivotJ is not zero
		notZero := findRowsNotZero(matrix, pivotJ, pivotI)
		// If there's no not zero column it's a free variable, otherwhise use first found as pivot
		if len(notZero) == 0 {
			freeVars = append(freeVars, pivotJ)
			pivotJ++
			continue
		}
		if notZero[0] != pivotI {
			matrix = matrix.move(notZero[0], pivotI)
		}
		if matrix[pivotI][pivotJ] != ONE {
			matrix = makePivotOne(matrix, pivotI, pivotJ)
		}
		for _, i := range findRowsNotZero(matrix, pivotJ, 0) {
			if i != pivotI {
				subt := slices.Clone(matrix[pivotI])
				subt.mult(matrix[i][pivotJ].num / matrix[i][pivotJ].den)
				matrix = subtractVector(matrix, i, subt)
			}
		}
		pivotI++
		pivotJ++
	}
	for j := pivotJ; j < len(matrix[0])-1; j++ {
		freeVars = append(freeVars, j)
	}
	return matrix, freeVars
}

func subtractVector(matrix Matrix, i1 int, val Vector) Matrix {
	matrix[i1] = matrix[i1].subtV(val)
	return matrix
}

func makePivotOne(matrix Matrix, pivotI, pivotJ int) Matrix {
	val := matrix[pivotI][pivotJ]
	if matrix[pivotI][pivotJ].num < 0 {
		matrix[pivotI] = matrix[pivotI].mult(-1)
		val = matrix[pivotI][pivotJ]
	}
	if val.den != 1 {
		matrix[pivotI] = matrix[pivotI].mult(val.den)
	}
	if val.num != 1 {
		matrix[pivotI] = matrix[pivotI].div(val.num)
	}
	return matrix
}

func findRowsNotZero(matrix Matrix, col int, minRow int) []int {
	rows := []int{}
	for i := minRow; i < len(matrix); i++ {
		if matrix[i][col].num != 0 {
			rows = append(rows, i)
		}
	}
	return rows
}

/************************
******* TYPES ***********
*************************/

type NodeLight struct {
	prevLights []bool
	button     []int
	depth      int
}

type Rational struct {
	num int
	den int
}

func (r Rational) print() {
	if r.den == 1 {
		fmt.Print(r.num)
	} else {
		fmt.Printf("%d/%d", r.num, r.den)
	}
}

func (r Rational) subt(val Rational) Rational {
	if val.num != 0 && r.den != val.den {
		lcm := lcm(r.den, val.den)
		r.den = lcm
		r.num = (r.num * lcm / r.den) - (val.num * lcm / val.den)
	} else {
		r.num -= val.num
	}
	r.simplify()
	return r
}

func (r Rational) div(n int) Rational {
	if n == 0 {
		panic("cannot divide by zero!!")
	}
	r.den *= n
	r.simplify()
	return r
}

func (r Rational) mult(n int) Rational {
	r.num *= n
	r.simplify()
	return r
}

func (r *Rational) simplify() {
	if r.den == 1 {
		return
	} else if r.num == 0 {
		r.den = 1
		return
	}
	if r.num%r.den == 0 {
		r.num = r.num / r.den
		r.den = 1
	} else {
		gcd := gcd(r.num, r.den)
		r.num = r.num / gcd
		r.den = r.den / gcd
	}
}

func gcd(a, b int) int {
	if b == 0 {
		return a
	}
	return int(math.Abs(float64(gcd(b, a%b))))
}

func lcm(a, b int) int {
	return int(math.Abs(float64(a * (b / gcd(a, b)))))
}

var ONE = Rational{1, 1}
var ZERO = Rational{0, 1}

type Vector []Rational

func (v Vector) print() {
	fmt.Print("[")
	for i, r := range v {
		r.print()
		if i < len(v)-1 {
			fmt.Print(" ")
		}
	}
	fmt.Print("]")
}

func (v Vector) subtV(subt Vector) Vector {
	for i, val := range v {
		v[i] = val.subt(subt[i])
	}
	return v
}

func (v Vector) div(n int) Vector {
	for i, val := range v {
		v[i] = val.div(n)
	}
	return v
}

func (v Vector) mult(n int) Vector {
	for i, val := range v {
		v[i] = val.mult(n)
	}
	return v
}

type Matrix []Vector

func (m Matrix) clone() Matrix {
	matrix := make(Matrix, len(m))
	for i, v := range m {
		matrix[i] = slices.Clone(v)
	}
	return matrix
}

func (m Matrix) print() {
	for _, v := range m {
		v.print()
		fmt.Println()
	}
	fmt.Println()
}

func (m Matrix) move(i1 int, i2 int) Matrix {
	aux := m[i1]
	m[i1] = m[i2]
	m[i2] = aux
	return m
}
