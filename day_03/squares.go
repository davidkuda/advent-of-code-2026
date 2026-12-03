package main

import (
	"fmt"
)

func findSquares(matrix [][]byte) int {
	fmt.Println("--------------")
	fmt.Println("findSquares():")
	var sol int

	var top, bottom, left, right int

	for top = 0; top < len(matrix)-1; top++ {
		fmt.Println("===================")
		fmt.Println("top:", top)
		for left = 0; left < len(matrix[0])-1; left++ {
			fmt.Println("-------------------")
			fmt.Println("left:", left)
			bottom = top + 1
			right = left + 1
			fmt.Printf("bottom: %d/%d\n", bottom, len(matrix)-1)
			fmt.Printf("right: %d/%d\n", right, len(matrix[0])-1)
			for bottom < len(matrix) && right < len(matrix[0]) {
				fmt.Println("checking square:", top, bottom, left, right)
				if isRectangle(matrix, top, bottom, left, right) {
					sol++
				}
				bottom++
				right++
			}
		}
	}

	return sol
}

func findRectangles(matrix [][]byte) int {
	fmt.Println("---------------------------")
	fmt.Println("findRectangles:")

	var sol int

	iterations := 0

	for top := range matrix {
		for bottom := len(matrix) - 1; bottom > top; bottom-- {
			for left := range matrix[top] {
				for right := len(matrix[0]) - 1; right > left; right-- {
					if isRectangle(matrix, top, bottom, left, right) {
						sol++
					}
				}
				iterations++
			}
		}
	}

	fmt.Println("")
	fmt.Println("iterations:", iterations)
	fmt.Println("")

	return sol
}

func isRectangle(matrix [][]byte, top, bottom, left, right int) bool {
	if matrix[top][left] == '#' &&
		matrix[top][right] == '#' &&
		matrix[bottom][left] == '#' &&
		matrix[bottom][right] == '#' {

		fmt.Println("match:", top, bottom, left, right)
		return true
	}
	return false
}
