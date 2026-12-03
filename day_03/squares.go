package main

import (
	"fmt"
)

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
