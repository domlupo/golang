// https://leetcode.com/problems/rotting-oranges/
// R is the number of rows, C is the number of Cols
// time complexity is O(R*C)
// space complexity is O(R*C)

package main

type pos994 struct {
	r, c, d int
}

func orangesRotting(grid [][]int) int {
	var fresh int
	var q []pos994
	for r := range grid {
		for c := range grid[0] {
			switch grid[r][c] {
			case 1:
				fresh++
			case 2:
				q = append(q, pos994{r: r, c: c})
			}
		}
	}

	var mins int
	directions := [][]int{{0, 1}, {0, -1}, {-1, 0}, {1, 0}}
	for len(q) > 0 {
		p := q[0]
		q = q[1:]
		mins = p.d
		for _, d := range directions {
			r := p.r + d[0]
			c := p.c + d[1]
			if isFresh(grid, r, c) {
				fresh--
				grid[r][c] = 2
				q = append(q, pos994{r: r, c: c, d: p.d + 1})
			}
		}
	}

	if fresh == 0 {
		return mins
	}
	return -1
}

func isFresh(grid [][]int, r, c int) bool {
	return r >= 0 && r < len(grid) && c >= 0 && c < len(grid[0]) && grid[r][c] == 1
}
