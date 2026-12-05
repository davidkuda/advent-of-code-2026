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

func solve(operations []func(string) string) int {
	resultSet := make(map[string]bool)

	var combinations int
	// we expect n**k combinations -> 9**3 -> 729
	// where n is number of available options (9)
	// and k is number of positions (3)
	expectedNumberOfCombinations := pow(len(operations), 3)

	for _, o0 := range operations {
		for _, o1 := range operations {
			for _, o2 := range operations {
				combinations++
				result := o2(o1(o0("0")))
				resultSet[result] = true
			}
		}
	}

	fmt.Println("combinations:", combinations)
	fmt.Println("expected combinations:", expectedNumberOfCombinations)

	var sum int
	for key, _ := range resultSet {
		sum += atoi(key)
	}

	return sum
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
	} else {
		return num + "1"
	}
}

func multiplyFive(num string) string {
	i := atoi(num)
	return strconv.Itoa(i * 5)
}

func appendSix(num string) string {
	if num == "0" {
		return "6"
	} else {
		return num + "6"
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
	return fmt.Sprintf("%o", atoi(num))
}

func multiplySeven(num string) string {
	i := atoi(num)
	return strconv.Itoa(i * 7)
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
