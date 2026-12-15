// https://leetcode.com/problems/construct-quad-tree/
// N is the number of rows and cols
// time complexity is O(N*N)
// space complexity is O(log(N))

package main

type Node427 struct {
	Val         bool
	IsLeaf      bool
	TopLeft     *Node427
	TopRight    *Node427
	BottomLeft  *Node427
	BottomRight *Node427
}

func construct(grid [][]int) *Node427 {
	return build(grid, 0, 0, len(grid))
}

func build(grid [][]int, row, col, n int) *Node427 {
	v := grid[row][col]
	for r := row; r < row+n; r++ {
		for c := col; c < col+n; c++ {
			if grid[r][c] != v {
				h := n / 2
				return &Node427{
					TopLeft:     build(grid, row, col, h),
					TopRight:    build(grid, row, col+h, h),
					BottomLeft:  build(grid, row+h, col, h),
					BottomRight: build(grid, row+h, col+h, h),
				}
			}
		}
	}
	return &Node427{Val: v == 1, IsLeaf: true}
}
