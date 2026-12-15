// https://leetcode.com/problems/single-element-in-a-sorted-array
// N is the length of nums
// time complexity is O(log(N))
// space complexity is O(1)

package main

func singleNonDuplicate(nums []int) int {
	l, r := 0, len(nums)-1
	for l < r {
		m := (l + r) / 2
		if m%2 == 1 {
			m--
		}
		if nums[m] == nums[m+1] {
			l = m + 2
		} else {
			r = m
		}
	}
	return nums[l]
}
