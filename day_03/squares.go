package main

func findSquares(matrix [][]byte) int {
	var sol int

	var top, bottom, left, right int

	for top = 0; top < len(matrix); top++ {

		for left = 0; left < len(matrix[0]); left++ {
			if matrix[top][left] != '#' {
				continue
			}

			bottom = top + 1
			right = left + 1
			for bottom < len(matrix) && right < len(matrix[0]) {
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

	return sol
}

func isRectangle(matrix [][]byte, top, bottom, left, right int) bool {
	if matrix[top][left] == '#' &&
		matrix[top][right] == '#' &&
		matrix[bottom][left] == '#' &&
		matrix[bottom][right] == '#' {

		return true
	}
	return false
}
