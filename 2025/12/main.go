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

func (shape Shape) equals(other Shape) bool {
	if shape.id != other.id {
		return false
	}
	for y := 0; y < len(shape.tiles); y++ {
		for x := 0; x < len(shape.tiles[y]); x++ {
			if shape.tiles[y][x] != other.tiles[y][x] {
				return false
			}
		}
	}
	return true
}

func (shape Shape) print() {
	for y := 0; y < len(shape.tiles); y++ {
		for x := 0; x < len(shape.tiles[y]); x++ {
			if shape.tiles[y][x] {
				fmt.Print("#")
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
	fmt.Println(shape.tileCount)
	fmt.Println()
}

func (shape Shape) rotate90() Shape {
	newTiles := make([][]bool, len(shape.tiles[0]))
	for y := 0; y < len(newTiles); y++ {
		newTiles[y] = make([]bool, len(shape.tiles))
	}
	for y := 0; y < len(shape.tiles); y++ {
		for x := 0; x < len(shape.tiles[y]); x++ {
			newTiles[x][len(shape.tiles)-1-y] = shape.tiles[y][x]
		}
	}
	return Shape{id: shape.id, tiles: newTiles, tileCount: shape.tileCount}
}

func (shape Shape) flipHorizontal() Shape {
	newTiles := make([][]bool, len(shape.tiles))
	for y := 0; y < len(shape.tiles); y++ {
		newTiles[y] = make([]bool, len(shape.tiles[y]))
		for x := 0; x < len(shape.tiles[y]); x++ {
			newTiles[y][len(shape.tiles[y])-1-x] = shape.tiles[y][x]
		}
	}
	return Shape{id: shape.id, tiles: newTiles, tileCount: shape.tileCount}
}

func (shape Shape) flipVertical() Shape {
	newTiles := make([][]bool, len(shape.tiles))
	for y := 0; y < len(shape.tiles); y++ {
		newTiles[len(shape.tiles)-1-y] = make([]bool, len(shape.tiles[y]))
		for x := 0; x < len(shape.tiles[y]); x++ {
			newTiles[len(shape.tiles)-1-y][x] = shape.tiles[y][x]
		}
	}
	return Shape{id: shape.id, tiles: newTiles, tileCount: shape.tileCount}
}

func addIfNotExists(shapes []Shape, shape Shape) []Shape {
	for _, s := range shapes {
		if s.equals(shape) {
			return shapes
		}
	}
	return append(shapes, shape)
}

type Solution struct {
	grid              [][]bool
	neededShapeCounts map[int]int
	emptyTiles        int
}

func (sol Solution) clone() Solution {
	newGrid := make([][]bool, len(sol.grid))
	for y := 0; y < len(sol.grid); y++ {
		newGrid[y] = make([]bool, len(sol.grid[y]))
		for x := 0; x < len(sol.grid[y]); x++ {
			newGrid[y][x] = sol.grid[y][x]
		}
	}
	newShapeCounts := make(map[int]int)
	for k, v := range sol.neededShapeCounts {
		newShapeCounts[k] = v
	}
	return Solution{grid: newGrid, neededShapeCounts: newShapeCounts, emptyTiles: sol.emptyTiles}
}

func (sol Solution) print() {
	for y := 0; y < len(sol.grid); y++ {
		for x := 0; x < len(sol.grid[y]); x++ {
			if sol.grid[y][x] {
				fmt.Print("#")
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
	fmt.Println("Shape counts:", sol.neededShapeCounts)
	fmt.Println("Empty tiles:", sol.emptyTiles)
	fmt.Println()
}

func (sol Solution) serialize() string {
	result := ""
	for y := 0; y < len(sol.grid); y++ {
		for x := 0; x < len(sol.grid[y]); x++ {
			if sol.grid[y][x] {
				result += "#"
			} else {
				result += "."
			}
		}
		result += "|"
	}
	return result
}

func (sol Solution) placeShape(shape Shape, startX, startY int) (bool, *Solution) {
	for y := 0; y < len(shape.tiles); y++ {
		for x := 0; x < len(shape.tiles[y]); x++ {
			if shape.tiles[y][x] {
				gridX := startX + x
				gridY := startY + y
				if gridX < 0 || gridX >= len(sol.grid[0]) || gridY < 0 || gridY >= len(sol.grid) {
					return false, nil
				}
				if sol.grid[gridY][gridX] {
					return false, nil
				}
			}
		}
	}
	newSol := sol.clone()
	for y := 0; y < len(shape.tiles); y++ {
		for x := 0; x < len(shape.tiles[y]); x++ {
			if shape.tiles[y][x] {
				gridX := startX + x
				gridY := startY + y
				newSol.grid[gridY][gridX] = true
			}
		}
	}
	newSol.neededShapeCounts[shape.id]--
	return true, &newSol
}

func (sol Solution) isComplete() bool {
	for _, v := range sol.neededShapeCounts {
		if v > 0 {
			return false
		}
	}
	return true
}

type Problem struct {
	x                 int
	y                 int
	neededShapeCounts map[int]int
}

func main() {
	testinput := `0:
###
##.
##.

1:
###
##.
.##

2:
.##
###
##.

3:
##.
###
##.

4:
###
#..
###

5:
###
.#.
###

4x4: 0 0 0 0 2 0
12x5: 1 0 1 0 2 2
12x5: 1 0 1 0 3 2`

	rawinput, _ := os.ReadFile("../inputs/2025/12.txt")
	input := string(rawinput)
	fmt.Println(testinput)

	//	input := testinput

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
			shape.print()
			hflipped := shape.flipHorizontal()
			hflipped.print()
			shapes = addIfNotExists(shapes, shape)
			vflipped := shape.flipVertical()
			vflipped.print()
			shapes = addIfNotExists(shapes, hflipped)
			for r := 0; r < 3; r++ {
				shape = shape.rotate90()
				shape.print()
				shapes = addIfNotExists(shapes, shape)
				hflipped := shape.flipHorizontal()
				hflipped.print()
				shapes = addIfNotExists(shapes, hflipped)
				vflipped := shape.flipVertical()
				vflipped.print()
				shapes = addIfNotExists(shapes, vflipped)
			}
			fmt.Println("=====")
			for _, s := range shapes {
				s.print()
			}
		}
	}

mainLoop:
	for _, problem := range problems {
		//		if problemId > 0 {
		//			break
		//		}
		fmt.Println("Solving problem:", problem)
		initialGrid := make([][]bool, problem.y)
		for y := 0; y < problem.y; y++ {
			initialGrid[y] = make([]bool, problem.x)
		}
		initialSolution := Solution{grid: initialGrid, neededShapeCounts: make(map[int]int), emptyTiles: 0}
		for k, v := range problem.neededShapeCounts {
			initialSolution.neededShapeCounts[k] = v
		}
		fmt.Println("Initial solution:", initialSolution)

		totalTiles := problem.x * problem.y
		totalNeededTiles := 0
		for shapeId, count := range problem.neededShapeCounts {
			totalNeededTiles += shapes[shapeId].tileCount * count
		}

		fmt.Println("Total tiles:", totalTiles, "Total needed tiles:", totalNeededTiles)
		maxEmptyTiles := totalTiles - totalNeededTiles

		solutions := []Solution{initialSolution}

		for y := 0; y < problem.y; y++ {
			for x := 0; x < problem.x; x++ {
				fmt.Println("Placing at:", y, x)
				nextSolutions := make([]Solution, 0)
				consideredSolutions := make(map[string]bool)
				for _, sol := range solutions {
					unchangedSolution := sol.clone()
					if unchangedSolution.grid[y][x] == false {
						unchangedSolution.emptyTiles++
					}
					if unchangedSolution.emptyTiles <= maxEmptyTiles {
						nextSolutions = append(nextSolutions, unchangedSolution)
						consideredSolutions[unchangedSolution.serialize()] = true
					}
					for _, shape := range shapes {
						if sol.neededShapeCounts[shape.id] == 0 {
							continue
						}
						placed, newSol := sol.placeShape(shape, x, y)
						if placed && !consideredSolutions[newSol.serialize()] {
							if newSol.grid[y][x] == false {
								newSol.emptyTiles++
							}
							if newSol.emptyTiles <= maxEmptyTiles {
								nextSolutions = append(nextSolutions, *newSol)
								consideredSolutions[newSol.serialize()] = true
								if newSol.isComplete() {
									fmt.Println("Found complete solution:")
									newSol.print()
									continue mainLoop
								}
							}
						}
					}
				}
				solutions = nextSolutions
				fmt.Println(len(solutions))
				//				for _, sol := range solutions {
				//					sol.print()
				//				}
			}
		}
	}

}
