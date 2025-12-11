package main

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func atoi(s string) int {
	value, _ := strconv.Atoi(s)
	return value
}

type Point struct {
	x  int
	y  int
	z  int
	id string
}

type Component struct {
	points []Point
}

type Edge struct {
	p1       Point
	p2       Point
	distance float64
}

func main() {
	rawinput, _ := os.ReadFile("../inputs/2025/8.txt")
	input := string(rawinput)

	lines := strings.Split(input, "\n")

	points := make([]Point, 0)
	componentMap := make(map[string]*Component)
	edges := make([]Edge, 0)

	for _, line := range lines {
		if line == "" {
			continue
		}
		segments := strings.Split(line, ",")
		point := Point{atoi(segments[0]), atoi(segments[1]), atoi(segments[2]), line}
		points = append(points, point)
		component := Component{[]Point{point}}
		componentMap[point.id] = &component
	}

	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			p1 := points[i]
			p2 := points[j]
			dx := p1.x - p2.x
			dy := p1.y - p2.y
			dz := p1.z - p2.z
			distance := math.Sqrt(float64(dx*dx + dy*dy + dz*dz))
			edges = append(edges, Edge{p1, p2, distance})
		}
	}
	slices.SortFunc(edges, func(a, b Edge) int {
		return cmp.Compare(a.distance, b.distance)
	})

	for i := 0; true; i++ {
		edge := edges[i]
		if componentMap[edge.p1.id] != componentMap[edge.p2.id] {
			componentMap[edge.p1.id].points = append(componentMap[edge.p1.id].points, componentMap[edge.p2.id].points...)
			for _, p := range componentMap[edge.p2.id].points {
				componentMap[p.id] = componentMap[edge.p1.id]
			}
		}

		circuits := make(map[*Component]int)
		for _, c := range componentMap {
			circuits[c] = len(c.points)
		}

		if i == 1000-1 { // part 1
			sizes := slices.Collect(maps.Values(circuits))
			sort.Sort(sort.Reverse(sort.IntSlice(sizes)))
			fmt.Println(sizes[0] * sizes[1] * sizes[2])
		}

		if len(circuits) == 1 { // part 2
			fmt.Println(edge.p1.x * edge.p2.x)
			break
		}
	}
}
