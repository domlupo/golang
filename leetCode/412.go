// https://leetcode.com/problems/fizz-buzz/
// N is the length of n
// time complexity is O(N)
// space complexity is O(1)

package main

import "strconv"

func fizzBuzz(n int) []string {
	ans := make([]string, n+1)
	for i := range ans {
		if i%3 == 0 && i%5 == 0 {
			ans[i] = "FizzBuzz"
		} else if i%3 == 0 {
			ans[i] = "Fizz"
		} else if i%5 == 0 {
			ans[i] = "Buzz"
		} else {
			ans[i] = strconv.Itoa(i)
		}
	}
	return ans[1:]
}
