// https://leetcode.com/problems/unique-paths-ii/
// M is the number of rows, N is the numbers of columns
// time complexity is O(M * N)
// space complexity is O(N)

package main

func uniquePathsWithObstacles(obstacleGrid [][]int) int {
	dp := make([]int, len(obstacleGrid[0]))

	for i := range dp {
		if obstacleGrid[0][i] == 1 {
			break
		}
		dp[i] = 1
	}

	for r := 1; r < len(obstacleGrid); r++ {
		next := make([]int, len(dp))
		for c := range dp {
			if obstacleGrid[r][c] == 1 {
				continue
			}

			if c == 0 {
				next[c] = dp[c]
			} else {
				next[c] = dp[c] + next[c-1]
			}
		}
		dp = next
	}

	return dp[len(dp)-1]
}
