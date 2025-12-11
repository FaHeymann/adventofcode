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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

type Point struct {
	x int
	y int
}

type HorizontalLine struct {
	y    int
	xMin int
	xMax int
}

type VerticalLine struct {
	x    int
	yMin int
	yMax int
}

func direction(from, to Point) string {
	dx := to.x - from.x
	if dx > 0 {
		return "E"
	}
	if dx < 0 {
		return "W"
	}

	dy := to.y - from.y
	if dy > 0 {
		return "S"
	}
	if dy < 0 {
		return "N"
	}
	return ""
}

func borderPoint(p Point, directionBefore, directionAfter string) Point {
	if directionBefore == "N" && directionAfter == "E" {
		return Point{p.x - 1, p.y - 1}
	}
	if directionBefore == "E" && directionAfter == "S" {
		return Point{p.x + 1, p.y - 1}
	}
	if directionBefore == "S" && directionAfter == "W" {
		return Point{p.x + 1, p.y + 1}
	}
	if directionBefore == "W" && directionAfter == "N" {
		return Point{p.x - 1, p.y + 1}
	}

	if directionBefore == "N" && directionAfter == "W" {
		return Point{p.x - 1, p.y + 1}
	}
	if directionBefore == "W" && directionAfter == "S" {
		return Point{p.x + 1, p.y + 1}
	}
	if directionBefore == "S" && directionAfter == "E" {
		return Point{p.x + 1, p.y - 1}
	}
	if directionBefore == "E" && directionAfter == "N" {
		return Point{p.x - 1, p.y - 1}
	}

	return Point{}
}

func main() {
	rawinput, _ := os.ReadFile("../inputs/2025/9.txt")
	input := string(rawinput)

	points := make([]Point, 0)
	for _, line := range strings.Split(input, "\n") {
		if line == "" {
			continue
		}
		x := atoi(strings.Split(line, ",")[0])
		y := atoi(strings.Split(line, ",")[1])
		points = append(points, Point{x, y})
	}

	prevDirection := direction(points[len(points)-1], points[0])
	prevBorderPoint := borderPoint(points[len(points)-1], direction(points[len(points)-2], points[len(points)-1]), prevDirection)

	borderHorizontalLines := make([]HorizontalLine, 0)
	borderVerticalLines := make([]VerticalLine, 0)

	for i, point := range points {
		nextDirection := direction(point, points[(i+1)%len(points)])
		nextBorderPoint := borderPoint(point, prevDirection, nextDirection)

		if prevBorderPoint.y == nextBorderPoint.y {
			line := HorizontalLine{
				y:    prevBorderPoint.y,
				xMin: min(prevBorderPoint.x, nextBorderPoint.x),
				xMax: max(prevBorderPoint.x, nextBorderPoint.x),
			}
			borderHorizontalLines = append(borderHorizontalLines, line)
		} else {
			line := VerticalLine{
				x:    prevBorderPoint.x,
				yMin: min(prevBorderPoint.y, nextBorderPoint.y),
				yMax: max(prevBorderPoint.y, nextBorderPoint.y),
			}
			borderVerticalLines = append(borderVerticalLines, line)
		}

		prevDirection = nextDirection
		prevBorderPoint = nextBorderPoint
	}

	maxFound := 0
	maxFound2 := 0
	for i := 0; i < len(points); i++ {
		for j := 0; j < i; j++ {
			minX := min(points[i].x, points[j].x)
			maxX := max(points[i].x, points[j].x)
			minY := min(points[i].y, points[j].y)
			maxY := max(points[i].y, points[j].y)

			validFor2 := true

			for _, hLine := range borderHorizontalLines {
				if minY <= hLine.y && hLine.y <= maxY && !(hLine.xMax < minX || hLine.xMin > maxX) {
					validFor2 = false
				}
			}
			for _, vLine := range borderVerticalLines {
				if minX <= vLine.x && vLine.x <= maxX && !(vLine.yMax < minY || vLine.yMin > maxY) {
					validFor2 = false
				}
			}
			area := (maxX - minX + 1) * (maxY - minY + 1)
			if area > maxFound {
				maxFound = area
			}
			if validFor2 && area > maxFound2 {
				maxFound2 = area
			}
		}
	}
	fmt.Println(maxFound, maxFound2)
}
