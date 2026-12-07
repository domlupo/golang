// https://leetcode.com/problems/valid-anagram/
// N is the max length of s and t
// time complexity is O(N)
// space complexity is O(1)

package main

func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	counts := make(map[byte]int)
	var i int
	for i < len(s) {
		counts[s[i]]++
		counts[t[i]]--
		i++
	}

	for _, count := range counts {
		if count != 0 {
			return false
		}
	}
	return true
}
