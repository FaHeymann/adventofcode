package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/mitchellh/go-z3"
)

func atoi(s string) int {
	value, _ := strconv.Atoi(s)
	return value
}

func main() {
	testinput := `[.##.] (3) (1,3) (2) (2,3) (0,2) (0,1) {3,5,4,7}
[...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}
[.###.#] (0,1,2,3,4) (0,3,4) (0,1,2,4,5) (1,2) {10,11,11,5,10,5}`

	rawinput, _ := os.ReadFile("../inputs/2025/10.txt")
	input := string(rawinput)
	fmt.Println(testinput)

	//	input := testinput

	sum := 0

	for _, line := range strings.Split(input, "\n") {
		if line == "" {
			continue
		}
		components := strings.Split(line, " ")
		n := len(components[0]) - 2
		fmt.Println(n)

		goal := make([]int, n)
		goalString := components[len(components)-1][1 : len(components[len(components)-1])-1]
		for i, s := range strings.Split(goalString, ",") {
			goal[i] = atoi(s)
		}
		fmt.Println(goal)

		//		buttons := [][]bool{}
		//		minPresses := math.MaxInt32
		//		for i := 1; i < len(components)-1; i++ {
		//			button := make([]bool, n)
		//			buttonStrings := strings.Split(components[i][1:len(components[i])-1], ",")
		//			for _, s := range buttonStrings {
		//				index := atoi(s)
		//				button[index] = true
		//			}
		//			buttons = append(buttons, button)
		//
		//			initialState := State{0, make([]bool, n)}
		//			states := []State{initialState}
		//
		//			for _, button := range buttons {
		//				for _, state := range states {
		//					newState := State{state.presses + 1, make([]bool, n)}
		//					for i := 0; i < n; i++ {
		//						newState.config[i] = state.config[i] != button[i]
		//					}
		//					states = append(states, newState)
		//					if sameConfig(newState.config, goal) {
		//						if newState.presses < minPresses {
		//							minPresses = newState.presses
		//						}
		//					}
		//				}
		//			}
		//		}
		//		fmt.Println("=====")
		//		sum += minPresses

		buttons := [][]bool{}
		for i := 1; i < len(components)-1; i++ {
			button := make([]bool, n)
			buttonStrings := strings.Split(components[i][1:len(components[i])-1], ",")
			for _, s := range buttonStrings {
				index := atoi(s)
				button[index] = true
			}
			buttons = append(buttons, button)
		}

		fmt.Println("=====")
	}
	fmt.Println("Sum:", sum)

	// -------------------

	config := z3.NewConfig()
	ctx := z3.NewContext(config)
	config.Close()
	defer ctx.Close()

	// Logic:
	// x + y + z > 4
	// x + y < 2
	// z > 0
	// x != y != z
	// x, y, z != 0
	// x + y = -3

	// Create the solver
	s := ctx.NewSolver()
	defer s.Close()

	// Vars
	x := ctx.Const(ctx.Symbol("x"), ctx.IntSort())
	y := ctx.Const(ctx.Symbol("y"), ctx.IntSort())
	z := ctx.Const(ctx.Symbol("z"), ctx.IntSort())

	zero := ctx.Int(0, ctx.IntSort()) // To save repeats

	// x + y + z > 4
	s.Assert(x.Add(y, z).Gt(ctx.Int(4, ctx.IntSort())))

	// x + y < 2
	s.Assert(x.Add(y).Lt(ctx.Int(2, ctx.IntSort())))

	// z > 0
	s.Assert(z.Gt(zero))

	// x != y != z
	s.Assert(x.Distinct(y, z))

	// x, y, z != 0
	s.Assert(x.Eq(zero).Not())
	s.Assert(y.Eq(zero).Not())
	s.Assert(z.Eq(zero).Not())

	// x + y = -3
	s.Assert(x.Add(y).Eq(ctx.Int(-3, ctx.IntSort())))

	if v := s.Check(); v != z3.True {
		fmt.Println("Unsolveable")
		return
	}

	// Get the resulting model:
	m := s.Model()
	assignments := m.Assignments()
	m.Close()
	fmt.Printf("x = %s\n", assignments["x"])
	fmt.Printf("y = %s\n", assignments["y"])
	fmt.Printf("z = %s\n", assignments["z"])
}
