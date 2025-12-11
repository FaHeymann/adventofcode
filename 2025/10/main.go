package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/alex-ant/gomath/gaussian-elimination"
	"github.com/alex-ant/gomath/rational"
)

func atoi(s string) int {
	value, _ := strconv.Atoi(s)
	return value
}

type State struct {
	presses int
	config  []int
}

func (state State) serialize() string {
	output := ""
	for _, v := range state.config {
		output += strconv.Itoa(v) + ","
	}
	return output
}

func Print(a [][]float64, n int) {
	for i := 0; i < n; i++ {
		for j := 0; j <= n; j++ {
			fmt.Printf("%.2f\t", a[i][j])
		}
		fmt.Println()
	}
}

func Swap(a *[]float64, b *[]float64) {
	temp := *a
	*a = *b
	*b = temp
}

func GaussianElimination(a [][]float64, n int) {
	for i := 0; i < n; i++ {
		if a[i][i] == 0.0 {
			c := 1
			for (a[i][i] == 0) && (i+c < n) {
				Swap(&a[i], &a[i+c])
				c++
			}
		}
		for j := 0; j < n; j++ {
			if i != j {
				ratio := a[j][i] / a[i][i]
				for k := 0; k <= n; k++ {
					a[j][k] = a[j][k] - ratio*a[i][k]
				}
			}
		}
	}

	Print(a, n)
}

func sameConfig(a, b []int) bool {
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
func tooHigh(a, b []int) bool {
	for i := 0; i < len(a); i++ {
		if a[i] > b[i] {
			return true
		}
	}
	return false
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

	nr := func(i int64) rational.Rational {
		return rational.New(i, 1)
	}

	for _, line := range strings.Split(input, "\n") {
		if line == "" {
			continue
		}
		components := strings.Split(line, " ")
		n := len(components[0]) - 2
		fmt.Println(n)

		//		goal := make([]bool, n)
		//		goalString := strings.Split(components[0], "")
		//		for i := 1; i < len(components[0])-1; i++ {
		//			if goalString[i] == "#" {
		//				goal[i-1] = true
		//			}
		//		}
		goal2 := make([]int, n)
		goalString2 := components[len(components)-1][1 : len(components[len(components)-1])-1]
		for i, s := range strings.Split(goalString2, ",") {
			goal2[i] = atoi(s)
		}
		fmt.Println(goal2)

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

		//		distributionMap := make(map[int]int)
		//		for _, button := range buttons {
		//			for i := 0; i < n; i++ {
		//				if button[i] {
		//					distributionMap[i]++
		//				}
		//			}
		//		}
		//		slices.SortFunc(buttons, func(a, b []bool) int {
		//			countA := 0
		//			countB := 0
		//			for _, v := range a {
		//				if v {
		//					countA++
		//				}
		//			}
		//			for _, v := range b {
		//				if v {
		//					countB++
		//				}
		//			}
		//
		//			return cmp.Compare(countB, countA)
		//		})

		fmt.Println("Buttons:", buttons)
		//		fmt.Println("Distribution:", distributionMap)

		//		initialState := State{0, make([]int, n)}
		//		queue := []State{initialState}
		//
		//		visited := make(map[string]bool)

		//		for len(queue) > 0 {
		//			cur := queue[len(queue)-1]
		//			queue = queue[:len(queue)-1]
		//			fmt.Println("Visiting state:", cur.config, "presses:", cur.presses)
		//			if sameConfig(cur.config, goal2) {
		//				fmt.Println("Found solution:", cur.presses)
		//				break
		//			}
		//			for _, button := range buttons {
		//				newState := State{cur.presses + 1, make([]int, n)}
		//				for i := 0; i < n; i++ {
		//					newState.config[i] = cur.config[i]
		//					if button[i] {
		//						newState.config[i]++
		//					}
		//				}
		//				if visited[newState.serialize()] {
		//					continue
		//				}
		//				if tooHigh(newState.config, goal2) {
		//					continue
		//				}
		//				visited[newState.serialize()] = true
		//				queue = append(queue, newState)
		//			}
		//		}

		matrixWidth := len(buttons)
		if matrixWidth < len(goal2)+1 {
			matrixWidth = len(goal2) + 1
		}

		fmt.Println("Matrix width:", matrixWidth)

		hasLineWithAllOnes := false
		equations := make([][]rational.Rational, 0)
		for i := 0; i < len(goal2); i++ {
			allOnes := true
			equation := make([]rational.Rational, 0)
			for j := 0; j < matrixWidth; j++ {
				if j < len(buttons) {
					if buttons[j][i] {
						equation = append(equation, nr(1))
					} else {
						equation = append(equation, nr(0))
						allOnes = false
					}
				} else {
					equation = append(equation, nr(0))
				}
			}
			equation = append(equation, nr(int64(goal2[i])))

			hasOther := false
			for _, other := range equations {
				isSame := true
				for k := 0; k < len(equation); k++ {
					if equation[k].GetNumerator() != other[k].GetNumerator() {
						isSame = false
						break
					}
				}
				if isSame {
					hasOther = true
					break
				}
			}
			if !hasOther {
				equations = append(equations, equation)
			}
			if allOnes {
				hasLineWithAllOnes = true
			}
		}

		firstRunThrough := true

		minGoal := 10000000000
		for _, v := range goal2 {
			if v < minGoal {
				minGoal = v
			}
		}

		for target := minGoal; target <= 10000; target++ {
			if !hasLineWithAllOnes {
				totalEquation := make([]rational.Rational, 0)
				for i := 0; i < matrixWidth; i++ {
					if i < len(buttons) {
						totalEquation = append(totalEquation, nr(1))
					} else {
						totalEquation = append(totalEquation, nr(0))
					}
				}
				totalEquation = append(totalEquation, nr(int64(target)))
				if firstRunThrough {
					equations = append(equations, totalEquation)
				} else {
					equations[len(equations)-1] = totalEquation
				}
			}

			if firstRunThrough {
				for _, eq := range equations {
					fmt.Println(eq)
				}
			}

			res, gausErr := gaussian.SolveGaussian(equations, false)
			if gausErr != nil {
				log.Fatal(gausErr)
			}

			isSolution := true

			for _, v := range res {
				if firstRunThrough {
					log.Println(v)
				}
				if v[0].LessThanNum(0) {
					isSolution = false
				}
			}
			if isSolution {
				fmt.Println("Found solution with total presses:", target)
				sum += target
				break
			}
			firstRunThrough = false
		}
		fmt.Println("=====")
	}
	fmt.Println("Sum:", sum)
}
