package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func atoi(s string) int {
	value, _ := strconv.Atoi(s)
	return value
}

func max(in string) (int, int) {
	decimal := 0
	position := 0
	for index, char := range in {
		if atoi(string(char)) > decimal {
			decimal = atoi(string(char))
			position = index
		}
	}
	return decimal, position
}

func solve(in string, length int) int {
	position := 0
	num := 0
	for i := 0; i < length; i++ {
		digit, nextPos := max(in[position : len(in)-(length-i-1)])
		position = position + nextPos + 1
		num += digit * int(math.Pow(10, float64(length-i-1)))
	}
	return num
}

func main() {
	rawinput, _ := os.ReadFile("../inputs/2025/3.txt")
	input := string(rawinput)

	lines := strings.Split(input, "\n")
	sum, sum2 := 0, 0

	for _, line := range lines {
		if line == "" {
			continue
		}
		sum += solve(line, 2)
		sum2 += solve(line, 12)
	}
	fmt.Println(sum, sum2)

}
