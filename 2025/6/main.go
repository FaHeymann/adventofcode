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

type Problem struct {
	Operator string
	Values   []int
}

func main() {
	rawinput, _ := os.ReadFile("../inputs/2025/6.txt")
	input := string(rawinput)

	lines := strings.Split(input, "\n")
	grid := make([][]string, 0)

	for _, line := range lines {
		if line == "" {
			continue
		}
		grid = append(grid, strings.Split(line, ""))
	}
	fmt.Println(grid)

	problems := make([]Problem, 0)
	curProblem := Problem{Values: make([]int, 0)}
	for column := 0; column < len(grid[0]); column++ {
		curNumber := ""
		for row := 0; row < len(grid)-1; row++ {
			if grid[row][column] != " " {
				curNumber += grid[row][column]
			}
		}
		if curNumber == "" {
			problems = append(problems, curProblem)
			curProblem = Problem{Values: make([]int, 0)}
		} else {
			curProblem.Values = append(curProblem.Values, atoi(curNumber))
			if grid[len(grid)-1][column] != " " {
				curProblem.Operator = grid[len(grid)-1][column]
			}
		}
	}
	problems = append(problems, curProblem)

	fmt.Println(problems)

	total := 0

	for _, problem := range problems {
		if problem.Operator == "*" {
			product := 1
			for _, value := range problem.Values {
				product *= value
			}
			total += product
		} else if problem.Operator == "+" {
			sum := 0
			for _, value := range problem.Values {
				sum += value
			}
			total += sum
		} else {
			fmt.Println("  Unknown operator:", problem.Operator)
		}
	}
	fmt.Println("Total:", total)

	//	total := 0
	//
	//	for column := 0; column < len(grid[0]); column++ {
	//		operator := grid[len(grid)-1][column]
	//		fmt.Println("Column", column, "operator:", operator)
	//		if operator == "*" {
	//			product := 1
	//			for row := 0; row < len(grid)-1; row++ {
	//				product *= atoi(grid[row][column])
	//			}
	//			fmt.Println("  Product:", product)
	//			total += product
	//		} else if operator == "+" {
	//			sum := 0
	//			for row := 0; row < len(grid)-1; row++ {
	//				sum += atoi(grid[row][column])
	//			}
	//			fmt.Println("  Sum:", sum)
	//			total += sum
	//		} else {
	//			fmt.Println("  Unknown operator:", operator)
	//		}
	//	}
	//	fmt.Println("Total:", total)

}
