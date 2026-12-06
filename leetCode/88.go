// https://leetcode.com/problems/merge-sorted-array
// N is passed n, M is passed m.
// time complexity is O(N+M)
// space complexity is O(1)

package main

func merge(nums1 []int, m int, nums2 []int, n int) {
	for i := len(nums1) - 1; i >= 0; i-- {
		if n == 0 || m >= 1 && nums1[m-1] > nums2[n-1] {
			nums1[i] = nums1[m-1]
			m--
		} else {
			nums1[i] = nums2[n-1]
			n--
		}
	}
}
