// https://leetcode.com/problems/jump-game/
// N is the length of nums
// time complexity is O(N)
// space complexity is O(1)

package main

func canJump(nums []int) bool {
	var maxPos int
	for i, n := range nums {
		if maxPos >= i {
			maxPos = max(maxPos, n+i)
		} else {
			return false
		}
	}
	return true
}
