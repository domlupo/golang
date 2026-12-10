// https://leetcode.com/problems/shortest-distance-to-a-character/
// N is the length of nums
// time complexity is O(N)
// space complexity is O(1)

package main

func shortestToChar(s string, c byte) []int {
	ans := make([]int, len(s))
	for i := range ans {
		ans[i] = len(ans)
	}

	l := -len(s)
	r := len(s) * 2
	for i := range s {
		other := len(s) - 1 - i
		if s[i] == c {
			l = i
		}
		if s[other] == c {
			r = other
		}
		ans[i] = min(ans[i], i-l)
		ans[other] = min(ans[other], r-other)
	}

	return ans
}
