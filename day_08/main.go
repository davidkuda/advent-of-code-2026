package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("hello world")

	inputS := "abcde"
	input := []byte(inputS)

	left, right := 0, 1

	passwordStart := 60
	passwordLength := 8

	extension := make([]byte, 100)
	copy(extension, input)

	reader := bufio.NewReader(os.Stdin)

	stringLength := len(input)
	iterations := 0

	for stringLength < passwordStart+passwordLength {

		for i, j := left, stringLength; i < right; i, j = i+1, j+1 {
			extension[j] = extension[i]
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
	fmt.Println(string(sol))
}
