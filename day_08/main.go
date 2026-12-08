package main

import (
	"fmt"
)

func main() {
	inputS := "gwcsktvn"
	input := []byte(inputS)
	passwordStart := 100000000000000 + 1573
	passwordLength := 16

	sol := solve2(input, passwordStart, passwordLength)
	fmt.Println("solution:", sol)

}

func solve2(input []byte, passwordStart, passwordLength int) string {

	var iterations int
	extension := input

	for {
		extension = extend(extension, iterations, iterations+1)
		if len(extension) > passwordStart+passwordLength {
			break
		}
		iterations++
	}

	return string(extension[passwordStart-1 : passwordStart+passwordLength-1])
}

func extend(input []byte, start int, by int) []byte {
	extension := make([]byte, len(input)+by)
	copy(extension, input)

	end := len(input)
	for i := range by {
		extension[end] = input[start+i]
		end++
	}

	left, right := len(input), end-1
	for left < right {
		extension[left], extension[right] = extension[right], extension[left]
		left++
		right--
	}

	return extension
}

func solve1(input []byte, passwordStart, passwordLength int) string {
	extension := make([]byte, len(input)+passwordStart+passwordLength*2)
	copy(extension, input)

	var left, right, iteration, end int

	// left position, goes one to left with each iteration
	left = 0

	// right end of span, span grows by one with each iteration
	right = 0

	iteration = 0

	// where to append the characters
	end = len(input)

	for end < passwordStart+passwordLength {
		left = iteration
		right = left + iteration + 1

		for r := right; r > left; r-- {
			extension[end] = extension[r-1]
			end++
		}

		fmt.Println(string(extension))

		iteration++
	}

	return string(extension[passwordStart-1 : passwordStart+passwordLength-1])
}
