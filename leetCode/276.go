// https://leetcode.com/problems/paint-fence/
// N is the passed n
// time complexity is O(N)
// space complexity is O(1)

package main

func numWays(n int, k int) int {
	if n == 1 {
		return k
	} else if n == 2 {
		return k * k
	}

	prev, curr := k, k*k
	for i := 2; i < n; i++ {
		prev, curr = curr, (k-1)*(prev+curr)
	}
	return curr
}
