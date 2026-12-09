// https://leetcode.com/problems/search-in-rotated-sorted-array/
// N is the length of nums
// time complexity is O(log(N))
// space complexity is O(1)

package main

func search33(nums []int, target int) int {
	l, r := 0, len(nums)-1

	for l <= r {
		m := (l + r) / 2
		n := nums[m]
		if n == target {
			return m
		}

		if nums[l] <= nums[m] {
			// left side sorted
			if target >= nums[l] && target <= nums[m] {
				r = m - 1
			} else {
				l = m + 1
			}
		} else {
			// right side sorted
			if target >= nums[m] && target <= nums[r] {
				l = m + 1
			} else {
				r = m - 1
			}
		}
	}

	return -1
}
