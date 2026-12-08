// https://leetcode.com/problems/fizz-buzz/
// N is the length of n
// time complexity is O(N)
// space complexity is O(1)

package main

import "strconv"

func fizzBuzz(n int) []string {
	ans := make([]string, n)
	for i := range n {
		n := i + 1
		if n%3 == 0 && n%5 == 0 {
			ans[i] = "FizzBuzz"
		} else if n%3 == 0 {
			ans[i] = "Fizz"
		} else if n%5 == 0 {
			ans[i] = "Buzz"
		} else {
			ans[i] = strconv.Itoa(n)
		}
	}
	return ans
}
