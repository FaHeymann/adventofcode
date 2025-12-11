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

func main() {
	rawinput, _ := os.ReadFile("../inputs/2025/5.txt")
	input := string(rawinput)

	parts := strings.Split(input, "\n\n")
	rangesRaw := strings.Split(parts[0], "\n")
	ranges := make([][2]int, len(rangesRaw))
	ids := strings.Split(parts[1], "\n")

	for i, r := range rangesRaw {
		rangeParts := strings.Split(r, "-")
		ranges[i] = [2]int{atoi(rangeParts[0]), atoi(rangeParts[1])}
	}

	fmt.Println(ids)
	fmt.Println(ranges)

	count := 0

outer:
	for _, id := range ids {
		if id == "" {
			continue
		}
		idNum := atoi(id)
		for _, r := range ranges {
			if idNum >= r[0] && idNum <= r[1] {
				count++
				continue outer
			}
		}
	}
	fmt.Println(count)
	count = 0

	for len(ranges) > 0 {
		current := ranges[0]
		count += (current[1] - current[0] + 1)
		newRanges := make([][2]int, 0)
		for _, otherRange := range ranges[1:] {
			if otherRange[1] < current[0] || otherRange[0] > current[1] {
				newRanges = append(newRanges, otherRange)
			} else if otherRange[0] < current[0] && otherRange[1] <= current[1] {
				newRanges = append(newRanges, [2]int{otherRange[0], current[0] - 1})
			} else if otherRange[1] > current[1] && otherRange[0] >= current[0] {
				newRanges = append(newRanges, [2]int{current[1] + 1, otherRange[1]})
			} else if otherRange[0] < current[0] && otherRange[1] > current[1] {
				newRanges = append(newRanges, [2]int{otherRange[0], current[0] - 1})
				newRanges = append(newRanges, [2]int{current[1] + 1, otherRange[1]})
			}
		}
		ranges = newRanges
	}
	fmt.Println(count)
}
