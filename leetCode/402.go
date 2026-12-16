// https://leetcode.com/problems/remove-k-digits/
// N is the length of nums
// time complexity is O(N)
// space complexity is O(N)

package main

import "strings"

func removeKdigits(num string, k int) string {
	var stack []byte
	for i := range num {
		c := num[i]
		for k > 0 && len(stack) > 0 && stack[len(stack)-1] > c {
			stack = stack[:len(stack)-1]
			k--
		}
		stack = append(stack, c)
	}
	stack = stack[:len(stack)-k] // remove whatever k is left from the end

	res := strings.TrimLeft(string(stack), "0")
	if res == "" {
		return "0"
	}
	return res
}
