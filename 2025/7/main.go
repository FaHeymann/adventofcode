package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	rawinput, _ := os.ReadFile("../inputs/2025/7.txt")
	input := string(rawinput)

	lines := strings.Split(input, "\n")
	grid := make([][]string, 0)

	for _, line := range lines {
		if line == "" {
			continue
		}
		grid = append(grid, strings.Split(line, ""))
	}

	active := make([]int, len(grid[0]))
	count := 0

	for i, line := range grid {
		if i == 0 {
			for j, char := range line {
				if char == "S" {
					active[j] = 1
				}
			}
		} else {
			newActive := make([]int, len(grid[0]))
			for j, char := range line {
				if active[j] > 0 {
					if char == "^" {
						if j > 0 {
							newActive[j-1] += active[j]
						}
						if j < len(line)-1 {
							newActive[j+1] += active[j]
						}
						count++
					} else {
						newActive[j] += active[j]
					}
				}
			}
			active = newActive
		}
	}

	sum := 0
	for _, v := range active {
		sum += v
	}
	fmt.Println(count, sum)
}
