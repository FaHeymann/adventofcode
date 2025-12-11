package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func atoi(s string) int {
	value, _ := strconv.Atoi(s)
	return value
}

type Device struct {
	id      string
	outputs []string
}

func run(
	devicesPointer *map[string]Device,
	start string,
	end string,
) int {
	ways := make(map[string]int)
	return solve(devicesPointer, &ways, start, end)
}

func solve(
	devicesPointer *map[string]Device,
	waysPointer *map[string]int,
	current string,
	end string,
) int {
	ways := *waysPointer
	devices := *devicesPointer
	if current == end {
		return 1
	}
	if val, ok := ways[current]; ok {
		return val
	}
	totalWays := 0
	for _, output := range devices[current].outputs {
		totalWays += solve(devicesPointer, waysPointer, output, end)
	}
	ways[current] = totalWays
	return totalWays
}

func main() {
	rawinput, _ := os.ReadFile("../inputs/2025/11.txt")
	input := string(rawinput)

	devices := make(map[string]Device)

	for _, line := range strings.Split(input, "\n") {
		if line == "" {
			continue
		}
		segments := strings.Split(line, ": ")
		device := Device{segments[0], strings.Split(segments[1], " ")}
		devices[device.id] = device
	}
	fmt.Println(run(&devices, "you", "out"))
	fmt.Println(run(&devices, "svr", "fft") * run(&devices, "fft", "dac") * run(&devices, "dac", "out"))

}
