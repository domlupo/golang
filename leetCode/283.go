// https://leetcode.com/problems/move-zeroes/
// N is the length of nums
// time complexity is O(N)
// space complexity is O(1)

package main

func moveZeroes(nums []int) {
	var i, zero int
	for i < len(nums) {
		if i < zero || nums[i] == 0 {
			i++
		} else if nums[zero] != 0 {
			zero++
		} else {
			nums[i], nums[zero] = nums[zero], nums[i]
		}
	}
}
