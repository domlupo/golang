// https://leetcode.com/problems/reverse-only-letters/
// N is the length of s
// time complexity is O(N)
// space complexity is O(N) because strings are not mutable in Go

package main

func reverseOnlyLetters(s string) string {
	bytes := []byte(s)
	l, r := 0, len(bytes)-1
	for l < r {
		if !isLetter(bytes[l]) {
			l++
		} else if !isLetter(bytes[r]) {
			r--
		} else {
			bytes[l], bytes[r] = bytes[r], bytes[l]
			l++
			r--
		}
	}
	return string(bytes)
}

func isLetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}
