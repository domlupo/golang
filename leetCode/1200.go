// https://leetcode.com/problems/minimum-absolute-difference/
// N is the length of arr
// time complexity is O(N*log(N))
// space complexity is O(log(N)). Golang uses pdqsort.

package main

import (
	"math"
	"slices"
)

func minimumAbsDifference(arr []int) [][]int {
	slices.Sort(arr)
	minAbsDiff := math.MaxInt
	var ans [][]int
	for n := 1; n < len(arr); n++ {
		diff := arr[n] - arr[n-1]
		if diff < minAbsDiff {
			ans = [][]int{}
			minAbsDiff = diff
		}

		if diff == minAbsDiff {
			ans = append(ans, []int{arr[n-1], arr[n]})
		}
	}
	return ans
}
