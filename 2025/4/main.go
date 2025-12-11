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

func isOccupied(grid [][]string, x, y int) bool {
	if y < 0 || y >= len(grid) || x < 0 || x >= len(grid[0]) {
		return false
	}
	return grid[y][x] == "@"
}

func countAdjacent(grid [][]string, x, y int) int {
	count := 0
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			if isOccupied(grid, x+dx, y+dy) {
				count++
			}
		}
	}
	return count
}

func main() {
	rawinput, _ := os.ReadFile("../inputs/2025/4.txt")
	input := string(rawinput)

	grid := make([][]string, 0)

	lines := strings.Split(input, "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		grid = append(grid, strings.Split(line, ""))
	}

	count := 0
	lastCount := -1
	printedFirst := false

	for count != lastCount {
		lastCount = count
		nextGrid := make([][]string, len(grid))
		for y := 0; y < len(grid); y++ {
			nextGrid[y] = make([]string, len(grid[y]))
			for x := 0; x < len(grid[y]); x++ {
				if grid[y][x] == "@" && countAdjacent(grid, x, y) < 4 {
					nextGrid[y][x] = "."
					count++
				} else {
					nextGrid[y][x] = grid[y][x]
				}
			}
		}
		grid = nextGrid
		if !printedFirst {
			printedFirst = true
			fmt.Println(count)
		}
	}
	fmt.Println(count)
}
