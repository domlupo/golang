// https://leetcode.com/problems/top-k-frequent-elements/
// N is the length of nums
// time complexity is O(N)
// space complexity is O(N)

package main

func topKFrequent347(nums []int, k int) []int {
	counts := make(map[int]int)
	for _, n := range nums {
		counts[n]++
	}
	buckets := make([][]int, len(nums)+1)
	for key, value := range counts {
		buckets[value] = append(buckets[value], key)
	}
	var ans []int
	for i := len(buckets) - 1; len(ans) < k; i-- {
		ans = append(ans, buckets[i]...)
	}
	return ans
}
