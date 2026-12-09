// https://leetcode.com/problems/maximal-square/
// R is the number of rows, C is the number of cols
// time complexity is O(R * C)
// space complexity is O(C)

package main

func maximalSquare(matrix [][]byte) int {
	dp := make([]int, len(matrix[0]))

	var ans int
	for r := range matrix {
		next := make([]int, len(dp))
		for c := range matrix[0] {
			if matrix[r][c] == '0' {
				continue
			}

			if c == 0 {
				next[c] = 1
			} else {
				next[c] = 1 + min(next[c-1], dp[c-1], dp[c])
			}
			ans = max(ans, next[c])
		}
		dp = next
	}

	return ans * ans
}
