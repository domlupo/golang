// https://leetcode.com/problems/maximum-product-of-three-numbers/
// N is the length of nums
// time complexity is O(N)
// space complexity is O(1)

package main

func maximumProduct(nums []int) int {
	min1 := 1001
	min2 := 1001

	max1 := -1001
	max2 := -1001
	max3 := -1001

	for _, n := range nums {
		if n < min1 {
			min2 = min1
			min1 = n
		} else if n < min2 {
			min2 = n
		}

		if n > max1 {
			max3 = max2
			max2 = max1
			max1 = n
		} else if n > max2 {
			max3 = max2
			max2 = n
		} else if n > max3 {
			max3 = n
		}
	}

	return max(min1*min2*max1, max1*max2*max3)
}
