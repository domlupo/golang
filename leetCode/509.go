// https://leetcode.com/problems/fibonacci-number/
// N is the passed n
// time complexity is O(N)
// space complexity is O(1)

package main

func fib(n int) int {
	prev, curr := 0, 1
	for range n {
		prev, curr = curr, prev+curr
	}
	return prev
}
