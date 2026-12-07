// https://leetcode.com/problems/missing-number/
// N is the length of nums
// time complexity is O(N)
// space complexity is O(1)

package main

func missingNumber(nums []int) int {
	var ans int
	for i := range nums {
		ans += (i + 1)
		ans -= nums[i]
	}
	return ans
}
