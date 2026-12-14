// https://leetcode.com/problems/number-of-islands/
// R is the number of rows, C is the number of cols
// time complexity is O(R * C)
// space complexity is O(R * C)
// lower space complexity if allowed to modified passed array

package main

func numIslands(grid [][]byte) int {
	visited := make([][]bool, len(grid))
	for i := range visited {
		visited[i] = make([]bool, len(grid[0]))
	}

	var ans int
	for r := range grid {
		for c := range grid[0] {
			ans += explore200(grid, visited, r, c)
		}
	}
	return ans
}

func explore200(grid [][]byte, visited [][]bool, r, c int) int {
	if r < 0 || r >= len(grid) || c < 0 || c >= len(grid[0]) || visited[r][c] || grid[r][c] == '0' {
		return 0
	}
	visited[r][c] = true
	explore200(grid, visited, r-1, c)
	explore200(grid, visited, r+1, c)
	explore200(grid, visited, r, c-1)
	explore200(grid, visited, r, c+1)
	return 1
}
