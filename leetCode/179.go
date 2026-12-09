// https://leetcode.com/problems/largest-number/
// N is the length of nums
// time complexity is O(N * log(N))
// space complexity is O(log(N))

package main

import (
	"slices"
	"strconv"
)

func largestNumber(nums []int) string {
	slices.SortFunc(nums, func(i, j int) int {
		iStr := strconv.Itoa(i)
		jStr := strconv.Itoa(j)
		ij, _ := strconv.Atoi(iStr + jStr)
		ji, _ := strconv.Atoi(jStr + iStr)
		if ij > ji {
			return -1
		} else {
			return 1
		}
	})

	var sum int
	var ans string
	for _, n := range nums {
		ans = ans + strconv.Itoa(n)
		sum += n
	}

	if sum == 0 {
		return "0"
	} else {
		return ans
	}
}
