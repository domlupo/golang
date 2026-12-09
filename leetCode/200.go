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
	for row := range grid {
		for col := range grid[0] {
			if !isLand(grid, row, col) || visited[row][col] {
				continue
			}

			ans += 1
			q := []int{row, col}
			for len(q) > 0 {
				r := q[0]
				c := q[1]
				q = q[2:]
				if !isLand(grid, r, c) || visited[r][c] {
					continue
				}
				visited[r][c] = true
				q = append(q, r-1, c, r+1, c, r, c-1, r, c+1)
			}
		}
	}
	return ans
}

func isLand(grid [][]byte, r, c int) bool {
	return r >= 0 && r < len(grid) && c >= 0 && c < len(grid[0]) && grid[r][c] == '1'
}
