package main

import (
	"fmt"
)

func findSquares(matrix [][]byte) int {
	fmt.Println("---------------------------")
	fmt.Println("findSquares:")

	var sol int

	visited := make(map[string]bool)

	iterations := 0

	for top := range matrix {
		for bottom := len(matrix) - 1; bottom > top; bottom-- {
			for left := range matrix[top] {
				for right := len(matrix[0]) - 1; right > left; right-- {
					if isSquare(matrix, visited, top, bottom, left, right) {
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

func isSquare(matrix [][]byte, visited map[string]bool, top, bottom, left, right int) bool {
	s := asString(top, bottom, left, right)
	if visited[s] {
		return false
	}

	if matrix[top][left] == '#' &&
		matrix[top][right] == '#' &&
		matrix[bottom][left] == '#' &&
		matrix[bottom][right] == '#' {

		fmt.Println("match:", top, bottom, left, right)
		visited[s] = true
		return true
	}
	return false
}

func asString(top, bot, left, right int) string {
	return fmt.Sprintf("%d-%d-%d-%d", top, bot, left, right)
}
