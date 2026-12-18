// https://leetcode.com/problems/third-maximum-number/solutions/
// N is the length of nums
// time complexity is O(N)
// space complexity is O(1)

package main

import "math"

func thirdMax(nums []int) int {
	first := math.MinInt
	second := math.MinInt
	third := math.MinInt

	for _, n := range nums {
		if n == first || n == second || n == third {
			continue
		}

		if n > first {
			third = second
			second = first
			first = n
		} else if n > second {
			third = second
			second = n
		} else if n > third {
			third = n
		}
	}

	if third == math.MinInt {
		return first
	} else {
		return third
	}
}
