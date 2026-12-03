package main

import (
	"fmt"
	"os"
)

func main() {
	chars := readInput()
	matrix := toMatrix(chars)

	// for _, row := range matrix {
	// 	fmt.Println(row)
	// }
	fmt.Println("rows:", len(matrix))
	fmt.Println("cols:", len(matrix[0]))

	sol := findSquares(matrix)
	fmt.Printf("there are %d squares in the given input.\n", sol)
}

func readInput() []byte {
	chars, err := os.ReadFile("./input.txt")
	if err != nil {
		fmt.Printf("could not read input.txt: %v\n", err)
		os.Exit(1)
	}

	if chars[len(chars)-1] == 10 {
		chars = chars[:len(chars)-1]
	}

	return chars
}

func toMatrix(chars []byte) [][]byte {
	// construct matrix representation:
	matrix := make([][]byte, 0)

	left := 0
	for right, char := range chars {
		if char == '\n' {
			matrix = append(matrix, chars[left:right])
			left = right + 1
		}
	}

	return matrix
}
