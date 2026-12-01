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

type Shape struct {
	id        int
	tiles     [][]bool
	tileCount int
}

type Problem struct {
	x                 int
	y                 int
	neededShapeCounts map[int]int
}

func main() {
	rawinput, _ := os.ReadFile("../inputs/2025/12.txt")
	input := string(rawinput)

	inputSections := strings.Split(input, "\n\n")
	shapes := make([]Shape, 0)
	problems := make([]Problem, 0)
	for i, section := range inputSections {
		if i == len(inputSections)-1 {
			for _, line := range strings.Split(section, "\n") {
				if line == "" {
					continue
				}
				parts := strings.Split(line, ": ")
				dimensions := strings.Split(parts[0], "x")
				problem := Problem{atoi(dimensions[0]), atoi(dimensions[1]), make(map[int]int)}
				for shapeId, countStr := range strings.Split(parts[1], " ") {
					problem.neededShapeCounts[shapeId] = atoi(countStr)
				}
				problems = append(problems, problem)
			}

		} else {
			shape := Shape{id: i, tiles: make([][]bool, 0), tileCount: 0}
			for j, line := range strings.Split(section, "\n") {
				if j == 0 {
					continue
				}
				row := make([]bool, 0)
				for _, char := range line {
					if char == '#' {
						row = append(row, true)
						shape.tileCount++
					} else {
						row = append(row, false)
					}
				}
				shape.tiles = append(shape.tiles, row)
			}
			shapes = append(shapes, shape)
		}
	}

	count := 0
	for _, problem := range problems {
		totalTiles := problem.x * problem.y
		totalNeededTiles := 0
		for shapeId, count := range problem.neededShapeCounts {
			totalNeededTiles += shapes[shapeId].tileCount * count
		}

		fmt.Println("Total tiles:", totalTiles, "Total needed tiles:", totalNeededTiles)
		if totalNeededTiles > totalTiles {
			fmt.Println("No solution possible")
		} else {
			count++
		}
	}
	fmt.Println("Total count of possible problems:", count)
}
