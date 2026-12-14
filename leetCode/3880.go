// https://leetcode.com/problems/minimum-absolute-difference-between-two-values/
// N is the length of nums
// time complexity is O(N)
// space complexity is O(1)

package main

func minAbsoluteDifference(nums []int) int {
	ans := len(nums)
	prevIndex, prevVal := -1, -1
	for i, n := range nums {
		if n == 0 {
			continue
		}
		if prevVal != -1 && prevVal != n {
			ans = min(ans, i-prevIndex)
		}
		prevIndex, prevVal = i, n
	}
	if ans == len(nums) {
		return -1
	}
	return ans
}
