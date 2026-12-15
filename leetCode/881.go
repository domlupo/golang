// https://leetcode.com/problems/boats-to-save-people/
// N is the number of people
// time complexity is O(N*log(N))
// space complexity is O(log(N)) due to pdqsort

package main

import "slices"

func numRescueBoats(people []int, limit int) int {
	slices.Sort(people)
	l, r := 0, len(people)-1
	var ans int
	for l <= r {
		if people[l]+people[r] <= limit {
			l++
			r--
		} else {
			r--
		}
		ans++
	}
	return ans
}
