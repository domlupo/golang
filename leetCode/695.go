// https://leetcode.com/problems/max-area-of-island/
// R is the number of rows, C is the number of cols
// time complexity is O(R*C)
// space complexity is O(R*C) even when modifying grid due to call stack

package main

func maxAreaOfIsland(grid [][]int) int {
	visited := make([][]bool, len(grid))
	for i := range visited {
		visited[i] = make([]bool, len(grid[0]))
	}

	var ans int
	for r := range grid {
		for c := range grid[0] {
			ans = max(ans, explore695(grid, visited, r, c))
		}
	}
	return ans
}

func explore695(grid [][]int, visited [][]bool, r, c int) int {
	if r < 0 || r >= len(grid) || c < 0 || c >= len(grid[0]) || grid[r][c] == 0 || visited[r][c] {
		return 0
	}
	visited[r][c] = true
	return 1 + explore695(grid, visited, r, c-1) + explore695(grid, visited, r, c+1) +
		explore695(grid, visited, r-1, c) + explore695(grid, visited, r+1, c)
}
