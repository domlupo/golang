// https://leetcode.com/problems/basic-calculator-ii/
// N is the length of string
// time complexity is O(N)
// space complexity is O(1)

package main

func calculate(s string) int {
	var ans, last, num int
	sign := byte('+')
	for i := 0; i < len(s); i++ {
		c := s[i]
		isDigit := c >= '0' && c <= '9'
		if isDigit {
			num = num*10 + int(c-'0')
		}
		if (!isDigit && c != ' ') || i == len(s)-1 {
			switch sign {
			case '+':
				ans += last
				last = num
			case '-':
				ans += last
				last = -num
			case '*':
				last *= num
			case '/':
				last /= num
			}
			sign, num = c, 0
		}
	}
	return ans + last
}
