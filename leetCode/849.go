// https://leetcode.com/problems/maximize-distance-to-closest-person/
// N is the length of nums
// time complexity is O(N)
// space complexity is O(1)

package main

func maxDistToClosest(seats []int) int {
	last, ans := -1, 0
	for i := range seats {
		if seats[i] == 1 {
			if last == -1 {
				ans = i
			} else {
				ans = max(ans, (i-last)/2)
			}
			last = i
		}
	}
	return max(ans, len(seats)-last-1)
}
