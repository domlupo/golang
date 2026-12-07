// https://leetcode.com/problems/contains-duplicate/
// N is the length of nums
// time complexity is O(1)
// space complexity is O(N)
// Also there is a sort solution:
// time complexity is O(N*log(N))
// space complexity is O(log(N))

package main

func containsDuplicate(nums []int) bool {
	seen := make(map[int]bool)

	for _, n := range nums {
		if ok := seen[n]; ok {
			return true
		}
		seen[n] = true
	}

	return false
}
