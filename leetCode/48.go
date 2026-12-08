// https://leetcode.com/problems/rotate-image/
// R is the number of rows, C is the number of cols
// time complexity is O(R*C)
// space complexity is O(1)

package main

func rotate(matrix [][]int) {
	// transpose
	for r := range matrix {
		for c := r + 1; c < len(matrix[0]); c++ {
			matrix[r][c], matrix[c][r] = matrix[c][r], matrix[r][c]
		}
	}

	// swap cols
	for row := range matrix[0] {
		l, r := 0, len(matrix[0])-1
		for l < r {
			matrix[row][l], matrix[row][r] = matrix[row][r], matrix[row][l]
			l++
			r--
		}
	}
}
