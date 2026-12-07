// https://leetcode.com/problems/word-pattern/
// N is the length of s and M is the length of pattern
// time complexity is O(N+M)
// space complexity is O(N)

package main

func wordPattern(pattern string, s string) bool {
	charToStrs := make(map[byte]string)
	strToChars := make(map[string]byte)

	var i, l int
	s = s + " "
	for r := range s {
		if i == len(pattern) {
			return false
		}

		if s[r] == ' ' {
			str := s[l:r]
			existChar, charOk := strToChars[str]
			if charOk && existChar != pattern[i] {
				return false
			}
			existStr, strOk := charToStrs[pattern[i]]
			if strOk && existStr != str {
				return false
			}
			strToChars[str] = pattern[i]
			charToStrs[pattern[i]] = str
			l = r + 1
			i++
		}
	}

	return i == len(pattern)
}
