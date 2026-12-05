package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	// input := "[/3] [1->9] [1] [*5] [6] [bksp] [0->8] [oct] [*7]"

	operations := []func(string) string{
		divideByThree,
		replaceOneWithNine,
		appendOne,
		multiplyFive,
		appendSix,
		backspace,
		replaceZeroWithEight,
		octal,
		multiplySeven,
	}

	sol := solve(operations)
	fmt.Println("sum of all numbers:", sol)
}

// this solves puzzle 2 of day 5:
func solve(operations []func(string) string) int {
	resultSet := make(map[string]bool)
	visited := make(map[string]int)

	dfs(operations, resultSet, visited, "0", 0)

	var sum int
	for key, _ := range resultSet {
		sum += atoi(key)
	}

	return sum
}

func dfs(
	ops []func(string) string,
	resultSet map[string]bool,
	visited map[string]int,
	result string,
	depth int,
) {
	if depth == 9 {
		return
	}

	if previousDepth, ok := visited[result]; ok && previousDepth <= depth {
		return
	}

	visited[result] = depth

	for _, op := range ops {
		next := op(result)
		resultSet[next] = true
		dfs(ops, resultSet, visited, next, depth+1)
	}
}

func divideByThree(num string) string {
	i := atoi(num)
	res := i / 3
	return strconv.Itoa(res)
}

func replaceZeroWithEight(num string) string {
	return strings.ReplaceAll(num, "0", "8")
}

func appendOne(num string) string {
	if num == "0" {
		return "1"
	} else if len(num) >= 4 {
		return num
	} else {
		return num + "1"
	}
}

func appendSix(num string) string {
	if num == "0" {
		return "6"
	} else if len(num) >= 4 {
		return num
	} else {
		return num + "6"
	}
}

func multiplyFive(num string) string {
	i := atoi(num)
	s := strconv.Itoa(i * 5)
	if len(s) > 4 {
		return num
	} else {
		return s
	}
}

func multiplySeven(num string) string {
	i := atoi(num)
	s := strconv.Itoa(i * 7)
	if len(s) > 4 {
		return num
	} else {
		return s
	}
}

func backspace(num string) string {
	if num == "0" || len(num) == 1 {
		return "0"
	} else {
		return num[:len(num)-1]
	}
}

func replaceOneWithNine(num string) string {
	return strings.ReplaceAll(num, "1", "9")
}

func octal(num string) string {
	s := fmt.Sprintf("%o", atoi(num))
	if len(s) > 4 {
		return num
	} else {
		return s
	}
}

func atoi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		fmt.Printf("failed to convert string to int string=%q: %v\n", s, err)
	}
	return i
}

func pow(n, k int) int {
	result := 1

	for range k {
		result *= n
	}

	return result
}
