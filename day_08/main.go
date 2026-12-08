package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	inputS := "abcde"
	input := []byte(inputS)
	passwordStart := 60
	passwordLength := 8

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

	fmt.Println(string(extension))

	return extension
}

func solve1(input []byte) string {
	left, right := 0, 1

	passwordStart := 60
	passwordLength := 8

	extension := make([]byte, 100)
	copy(extension, input)

	reader := bufio.NewReader(os.Stdin)

	stringLength := len(input)
	iterations := 0

	for stringLength < passwordStart+passwordLength {

		for i := right; i > left; i-- {
			extension[stringLength] = extension[i]
			stringLength++
		}

		left++
		iterations++
		right += iterations

		fmt.Println(string(extension))

		reader.ReadString('\n')
	}

	fmt.Println(extension)
	sol := extension[passwordStart : passwordStart+passwordLength]

	return string(sol)
}
