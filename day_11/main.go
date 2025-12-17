package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

const FILE = "input"

func main() {
	fmt.Println("Starting proccess at", time.Now().Format("15:04:05.000"))
	// Get file data
	b, err := os.ReadFile(FILE + "_1.txt")
	check(err)
	lines := strings.Split(string(b), "\r\n")
	res := getAllPathPart1(lines)
	fmt.Println("\tPART1: The solution is", res)
	fmt.Println("Part 1 finished and part 2 started at", time.Now().Format("15:04:05.000"))
	b, err = os.ReadFile(FILE + "_2.txt")
	check(err)
	lines = strings.Split(string(b), "\r\n")
	res = getAllPathPart2(lines)
	fmt.Println("\tPART2: The solution is", res)
	fmt.Println("Part 2 finished at", time.Now().Format("15:04:05.000"))
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func getAllPathPart1(lines []string) int {
	root := parseDevices(lines, "you")
	return getAllPathRecPart1(root)
}

func parseDevices(lines []string, rootCode string) (root *Device) {
	devices := Devices{}
	for _, l := range lines {
		// l format -> aaa: bbb ccc
		ls := strings.Split(l, " ")
		code := strings.TrimSuffix(ls[0], ":")
		d := devices.getOrAddDevice(code)
		connections := []*Device{}
		for _, connCode := range ls[1:] {
			connections = append(connections, devices.getOrAddDevice(connCode))
		}
		d.connections = connections
		if code == rootCode {
			root = d
		}
	}
	return
}

func getAllPathRecPart1(device *Device) int {
	if device.code == "out" {
		return 1
	}
	if device.countPaths != -1 {
		return device.countPaths
	}
	countPaths := 0
	for _, d := range device.connections {
		countPaths += getAllPathRecPart1(d)
	}
	device.countPaths = countPaths
	return device.countPaths
}

func getAllPathPart2(lines []string) int {
	root := parseDevicesPart2(lines, "svr")
	return getAllPathRecPart2(root, []string{"dac", "fft"})
}

func parseDevicesPart2(lines []string, rootCode string) (root *DevicePart2) {
	devices := DevicesPart2{}
	for _, l := range lines {
		// l format -> aaa: bbb ccc
		ls := strings.Split(l, " ")
		code := strings.TrimSuffix(ls[0], ":")
		d := devices.getOrAddDevice(code)
		connections := []*DevicePart2{}
		for _, connCode := range ls[1:] {
			connections = append(connections, devices.getOrAddDevice(connCode))
		}
		d.connections = connections
		if code == rootCode {
			root = d
		}
	}
	return
}

func getAllPathRecPart2(device *DevicePart2, restrictions []string) int {
	if device.code == "out" {
		if len(restrictions) == 0 {
			return 1
		} else {
			return 0
		}
	}
	if slices.Contains(restrictions, device.code) {
		restrictions = slices.Clone(restrictions)
		restrictions = slices.DeleteFunc(restrictions, func(s string) bool { return s == device.code })
	}
	mem := ""
	for _, r := range restrictions {
		mem += r
	}
	count, found := device.restrictionMem[mem]
	if found {
		return count
	}
	countPaths := 0
	for _, d := range device.connections {
		countPaths += getAllPathRecPart2(d, restrictions)
	}
	device.restrictionMem[mem] = countPaths
	return device.restrictionMem[mem]
}

/************************
******* TYPES ***********
*************************/

type Device struct {
	code        string
	countPaths  int
	connections []*Device
}

type Devices map[string]*Device

func (dd Devices) getOrAddDevice(code string) *Device {
	_, found := dd[code]
	if !found {
		d := Device{code, -1, []*Device{}}
		dd[code] = &d
	}
	return dd[code]
}

type DevicePart2 struct {
	code           string
	connections    []*DevicePart2
	restrictionMem map[string]int
}

type DevicesPart2 map[string]*DevicePart2

func (dd DevicesPart2) getOrAddDevice(code string) *DevicePart2 {
	_, found := dd[code]
	if !found {
		d := DevicePart2{code, []*DevicePart2{}, map[string]int{}}
		dd[code] = &d
	}
	return dd[code]
}
