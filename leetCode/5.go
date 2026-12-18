// https://leetcode.com/problems/longest-palindromic-substring/
// N is the length of s
// time complexity is O(N*N)
// space complexity is O(1)

package main

func longestPalindrome(s string) string {
	var ans string
	for i := range s {
		even := expand5(s, i-1, i)
		if len(even) > len(ans) {
			ans = even
		}
		odd := expand5(s, i, i)
		if len(odd) > len(ans) {
			ans = odd
		}
	}
	return ans
}

func expand5(s string, l, r int) string {
	for l >= 0 && r < len(s) && s[l] == s[r] {
		l--
		r++
	}
	return s[l+1 : r]
}
